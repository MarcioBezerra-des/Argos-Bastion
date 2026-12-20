# 04. Modelo de ameaças

Fase 0 · 2026-12-19 · Referências: OWASP ASVS 5.0, STRIDE, PROMPT-ARGOS seção 7

## Resultado

O maior risco é o **próprio Argos ser comprometido**. Ele concentra o acesso a firewalls, servidores e senhas de todos os clientes, então um invasor no Argos alcança todas as empresas de uma vez.

A defesa principal é limitar o dano. Mesmo com o servidor central comprometido, o invasor não pode ter:
- as credenciais de todas as empresas em texto aberto;
- conexão de entrada nas redes dos clientes;
- uma forma de apagar a auditoria e os backups.

## 1. Ativos a proteger

| Ativo | Por que importa |
|---|---|
| Credenciais do Bastion (OpenBao) | Dão acesso administrativo aos equipamentos dos clientes |
| Chaves e certificados dos coletores | Permitem se passar por um coletor ou alcançar a rede de um cliente |
| Sessões e MFA dos técnicos | Um técnico tem acesso a várias empresas |
| Dados de SOC e NOC | Revelam a topologia e as fraquezas dos clientes |
| Auditoria | Prova do que aconteceu. É alvo de apagamento |
| Backups | Cópia completa de tudo |

## 2. Atacantes

| Atacante | Capacidade |
|---|---|
| Externo sem conta | Força bruta, phishing, varredura da borda do gateway de apps |
| Usuário de uma empresa cliente | Tenta ver dados de outra empresa (IDOR, manipulação de ID) |
| Técnico malicioso ou com conta roubada | Usa acessos legítimos fora da atribuição |
| Rede de um cliente comprometida | Ataca o coletor e tenta subir para o servidor central |
| Cadeia de suprimentos | Dependência maliciosa no Go ou no npm, imagem de terceiro adulterada |
| Administrador da plataforma comprometido | Controle total da aplicação |

## 3. STRIDE por componente

| Componente | Ameaça | Defesa |
|---|---|---|
| Login | **S** força bruta com troca de IP | Limite por conta, IP, dispositivo e global, com contador atômico, espera progressiva e alerta |
| Login | **S** phishing de senha | MFA obrigatório. Passkey preferida, porque resiste a phishing |
| Login Entra | **S** token de outro diretório ou sem MFA | Lista de `tid` permitidos. Identidade por `oid`. Conferência de `acrs`. Na falta de prova, MFA do Argos |
| Sessão | **S** roubo de cookie | `__Host-`, `HttpOnly`, `Secure`, `SameSite=Strict`, duração curta e revogação. Nada de cookie com Domain |
| API | **E** acesso a outra empresa | Tenant vindo da sessão, permissão conferida por rota, RLS forçada e testes de isolamento |
| API | **T** injeção (SQL, LDAP, comando, URL) | Consultas parametrizadas, filtro LDAP escapado, nenhum shell, lista de destinos permitidos |
| API | **I** vazamento por erro | Erro genérico com código de rastreio. Detalhe só no log |
| Front | **T** XSS | React com escape, CSP com nonce, sem `dangerouslySetInnerHTML`, URLs de link só http e https |
| Front | **I** dados internos no pacote | Exemplos fora do build de produção. O CI procura endereços privados e domínios de clientes |
| Coletor | **S** coletor falso | Certificado cliente único por coletor, emitido pelo Argos e revogável |
| Coletor | **E** coletor comprometido pede dados de outra empresa | O hub amarra o certificado ao tenant e ignora qualquer tenant informado na mensagem |
| Coletor | **E** SSRF ou varredura fora do escopo | Destinos limitados às `networks` cadastradas da empresa. Nmap e captura exigem pedido e aprovação |
| Bastion | **I** técnico vê a senha | Credencial injetada pelo guacd. Revelar a senha exige MFA recente, motivo e alerta |
| Bastion | **R** negar acesso feito | Registro de sessão com motivo e gravação opcional |
| Bastion | **E** salto de um equipamento para outra empresa | O túnel usa só o coletor da empresa do alvo |
| OpenBao | **I** leitura em massa | Namespace por empresa, política mínima para a API, token de curta duração, auditoria do próprio OpenBao |
| Banco | **E** papel da aplicação ignora a RLS | `argos_app` sem `BYPASSRLS` e sem ser dono das tabelas. Banco sem acesso pela rede, exceto da VM |
| Auditoria | **T** apagar rastros | Só `INSERT`, cadeia de hash e cópia diária para destino imutável |
| Backup | **I/T** roubo ou ransomware | Cifra com chave fora do servidor e uma cópia imutável ou desconectada |
| Gateway de apps | **S** dispositivo roubado | Certificado por dispositivo, aprovação manual, revogação imediata e MFA no app |
| Exclusões | **D** exclusão em massa | Exclusão lógica, lixeira de 30 dias e alerta de exclusão em massa |

## 4. Comprometimento do próprio Argos

| Cenário | Efeito sem defesa | Defesa |
|---|---|---|
| RCE na API | Lê todo o banco e chama o OpenBao | Processo sem root, systemd endurecido. A API só lê segredos sob demanda, com token de vida curta e escopo por namespace. Alerta de leitura anormal no OpenBao |
| Root na VM | Acesso a tudo que está na VM | O OpenBao pode ir para uma VM própria quando a escala pedir. Unseal com chave fora da VM. Gravações cifradas por empresa |
| Conta de administrador da plataforma roubada | Muda permissões e cria acessos | Passkey obrigatória, rede restrita, alerta a cada mudança de permissão, aprovação dupla para dar acesso a empresas |
| Hub de coletores comprometido | Envia comandos aos coletores | Os coletores aceitam só tarefas assinadas e só de leitura até a Fase 6. A lista de ações permitidas fica no próprio coletor |
| Dependência maliciosa | Código hostil no build | Lockfile, `govulncheck`, `npm audit`, SBOM, revisão de dependências novas, build reproduzível e assinatura dos binários do coletor e dos apps |
| Backup vazado | Cópia de tudo | Cifra com chave fora do servidor. Segredos no OpenBao com cifra própria |

**Limitar o raio de dano.** Os coletores não aceitam conexões de entrada. Nenhuma rede de cliente precisa confiar na rede de outro cliente. As credenciais de cada empresa ficam em namespace próprio.

## 5. Lições do protótipo

Detalhes em `01-analise-prototipo.md`, seção 3.

- Não confiar em cabeçalho de proxy para identidade.
- Não usar cookie válido para vários subdomínios.
- Não colocar dados de exemplo com dados reais no build de produção.
- Não deixar sistemas auxiliares com um fator só.
- Não desligar a verificação TLS.
- Não devolver mensagem interna de erro.

## 6. Verificação

- Testes automáticos de isolamento entre empresas, em toda rota e toda tabela.
- Testes como um estranho: sem login, com outro perfil e com outra empresa.
- Varredura de segredos no pré-commit e no CI, incluindo o histórico.
- Auditoria de segurança ao fim de cada fase, usando o ASVS nível 2 como referência e o nível 3 no cofre e no login.
