# 02. Arquitetura

Fase 0 · 2026-12-19 · Decisões relacionadas: `adr/0001` a `adr/0005`

## Resultado

O Argos é um monólito modular em Go, com PostgreSQL, OpenBao e guacd. Tudo roda numa VM na rede da consultoria. Em cada cliente roda um coletor Go, que só abre conexões de saída, com TLS mútuo, para o servidor central.

A web abre só na rede da consultoria. Os aplicativos (Windows primeiro, depois Android) entram de fora por um gateway com TLS mútuo e dispositivo registrado.

O isolamento entre empresas é feito em três camadas:
- sessão validada no servidor;
- conferência de permissão em toda rota;
- Row-Level Security no PostgreSQL.

## 1. Diagrama

```mermaid
flowchart LR
  subgraph Consultoria["Rede da consultoria"]
    WEB["Navegador do técnico"]
    subgraph VM["VM Argos (Ubuntu 26.04)"]
      PROXY["Proxy TLS<br/>(Caddy ou Go)"]
      API["Argos API e web<br/>(Go, monólito)"]
      GW["Gateway de apps<br/>(mTLS)"]
      GUAC["guacd"]
      HUB["Hub de coletores<br/>(mTLS, gRPC)"]
    end
    PG[("PostgreSQL<br/>RLS + PITR")]
    BAO["OpenBao"]
    ZC["Zabbix central"]
    WC["Wazuh central"]
    KALI["VM Kali isolada"]
  end
  subgraph Cliente["Rede de cada cliente"]
    COL["Coletor Argos (Go)"]
    EQ["Firewalls, switches,<br/>servidores"]
    DC["Controlador de domínio"]
    ZL["Zabbix/Wazuh do cliente<br/>(se houver)"]
  end
  APP["App Windows ou Android"] -->|"mTLS, dispositivo aprovado"| GW
  WEB -->|"HTTPS"| PROXY --> API
  GW --> API
  API --> PG
  API --> BAO
  API --> GUAC
  API --> ZC
  API --> WC
  COL -->|"saída mTLS"| HUB --> API
  COL --> EQ
  COL -->|"LDAPS"| DC
  COL --> ZL
  GUAC -->|"túnel pelo coletor"| HUB
  API -.->|"Bastion"| KALI
```

Os bancos de dados e o OpenBao podem ficar na mesma VM no início. Na escala do primeiro ano (até 10 empresas, 1.000 equipamentos e 10 técnicos), o PostgreSQL pode ir para uma VM própria quando a carga pedir. Detalhes no documento `05-infraestrutura.md`.

## 2. Componentes

| Componente | Responsabilidade |
|---|---|
| **API e web** | Rotas REST, sessão, permissões, regras de negócio, entrega do front React. Módulos internos: `identity`, `tenancy`, `bastion`, `noc`, `soc`, `links`, `admin`, `audit`, `connectors` |
| **Hub de coletores** | Recebe as conexões dos coletores e identifica cada um pelo certificado cliente, que pertence a uma empresa. Envia tarefas e recebe dados |
| **Coletor** | Binário Go instalado no cliente. Executa conectores (Fortinet, SNMPv3, SSH, Redfish, LDAPS, Zabbix e Wazuh locais, Nmap e captura autorizados). Também serve de túnel para as sessões do Bastion. Nunca recebe conexão de entrada |
| **guacd** | Traduz RDP, VNC e SSH para o navegador. A conexão até o equipamento passa pelo coletor |
| **OpenBao** | Guarda credenciais de equipamentos, chaves de API e chaves de cifra. Um namespace por empresa |
| **PostgreSQL** | Dados de negócio com RLS. PITR com WAL arquivado |
| **Gateway de apps** | Entrada remota só para dispositivos registrados, com certificado de dispositivo revogável |

Regras de arquitetura:
- Não usar microsserviços sem necessidade demonstrada.
- Todo acesso a dado de empresa passa pelo módulo `tenancy`, que abre a transação com o `tenant_id` da sessão.

## 3. Fluxos de login

As duas formas de entrar exigem MFA. A sessão é criada e validada no servidor. Na web, ela fica em cookie `__Host-` com `HttpOnly`, `Secure` e `SameSite=Strict`. Nos apps, o token fica no armazenamento seguro do sistema.

### 3.1 Usuário de rede (Active Directory)

```mermaid
sequenceDiagram
  participant U as Técnico
  participant A as Argos API
  participant C as Coletor da empresa
  participant D as DC (LDAPS)
  U->>A: empresa/domínio, usuário, senha
  A->>A: limite por conta, IP, dispositivo e global (contador atômico)
  A->>C: pedido de bind (mTLS)
  C->>D: bind LDAPS
  D-->>C: ok ou falha
  C-->>A: resultado + grupos
  A-->>U: pede segundo fator
  U->>A: passkey (WebAuthn) ou TOTP
  A->>A: confere, cria sessão, registra auditoria
  A-->>U: cookie de sessão
```

- A senha passa pela memória do servidor e do coletor e nunca é gravada nem registrada em log.
- O limite de tentativas do Argos age antes do bloqueio do AD e usa espera progressiva.
- A mensagem de erro não revela se o usuário existe.
- Os técnicos da consultoria usam o AD da própria consultoria, por um coletor instalado na rede dela.

### 3.2 Microsoft Entra ID

- OpenID Connect com Authorization Code e PKCE. Só são aceitos os diretórios (`tid`) cadastrados para cada empresa.
- Identidade = `(iss, tid, oid)`. Nunca usar o e-mail ou o prefixo do UPN.
- Prova de MFA: o Acesso Condicional da empresa exige um *authentication context*. O Argos confere esse contexto no claim `acrs` e trata o *claims challenge*. O claim `amr` com `mfa` é só um sinal complementar.
- Se não for possível comprovar o MFA, o Argos exige o próprio segundo fator (passkey ou TOTP).

### 3.3 Conta de emergência

- Conta local com senha de 14 caracteres ou mais, hash Argon2id e passkey própria.
- A credencial fica guardada fora do sistema, em envelope lacrado ou cofre físico.
- Cada uso gera alerta para todos os administradores e um registro de auditoria em destaque.

### 3.4 Repetição do MFA

Pedir o MFA de novo, com validade de até 5 minutos, para:
- revelar senha;
- alterar permissão;
- excluir em massa;
- abrir sessão em equipamento marcado como crítico.

## 4. Caminho do acesso remoto (Bastion)

```mermaid
sequenceDiagram
  participant T as Técnico (navegador)
  participant A as Argos API
  participant B as OpenBao
  participant G as guacd
  participant C as Coletor do cliente
  participant E as Equipamento
  T->>A: abrir sessão no equipamento X, motivo
  A->>A: permissão + empresa + MFA recente se crítico
  A->>B: lê credencial (namespace da empresa)
  A->>G: parâmetros de conexão com credencial
  G->>C: túnel pelo hub (mTLS)
  C->>E: RDP, SSH ou HTTPS
  G-->>T: tela via WebSocket
  A->>A: registra quem, o quê, quando, duração e motivo
```

- O técnico não vê a senha. A credencial vai do OpenBao para o guacd e não passa pelo navegador.
- A gravação de sessão é configurável por empresa e o usuário é avisado na tela.
- O acesso HTTPS a interfaces web de equipamentos passa por proxy reverso no próprio Argos, que injeta a credencial quando o equipamento permite.
- A VM Kali é alcançada pelo mesmo caminho, como mais um alvo do Bastion.

## 5. Modelo multiempresa

| Regra | Implementação |
|---|---|
| Toda tabela de cliente tem `tenant_id` | Coluna `NOT NULL`, chave estrangeira para `tenants` e índice composto |
| RLS ativa | `ENABLE` e `FORCE ROW LEVEL SECURITY`. A política compara com `current_setting('app.tenant_id')` |
| A aplicação não ignora a RLS | O papel `argos_app` não é dono das tabelas e não tem `BYPASSRLS`. As migrações usam o papel `argos_owner`, separado |
| A empresa vem da URL e é conferida a cada requisição | Rotas de empresa usam `/api/tenants/{tenant}/...`, para cada aba do navegador poder mostrar uma empresa. O `tenancy.Guard` pega o usuário da sessão e confere no banco, a cada requisição, a atribuição ativa (empresa ativa, usuário ativo). Sem atribuição, a resposta é 404, igual à de empresa inexistente. Os handlers usam `tenancy.Tx`, que define `app.tenant_id` só na transação (decisão de 2026-12-20, tarefa 1.4) |
| Técnico com várias empresas | Tabela `tenant_assignments`. Após o login, a tela de escolha mostra "Geral" no topo e as empresas atribuídas em ordem alfabética. O "Geral" faz uma consulta por empresa atribuída, cada uma com seu `SET LOCAL app.tenant_id`, e junta os resultados na aplicação. Nunca faz uma consulta sem filtro |
| Visão Geral é só leitura | No Geral, ações de escrita e de acesso, como reconhecer alerta ou abrir sessão no Bastion, primeiro trocam a empresa ativa para a empresa do item, com aviso visível. Assim cada ação roda com uma única empresa ativa |
| Usuário do cliente | Atribuído a uma única empresa |
| Empresa ativa visível | O cabeçalho mostra sempre a empresa ativa. Ações críticas pedem que o usuário digite o nome da empresa |
| Testes | Para cada rota e cada tabela, um teste tenta ler e escrever dado de outra empresa e precisa falhar |

Dados da própria plataforma, como a lista de empresas e os perfis globais, ficam em tabelas sem `tenant_id`. Elas só são acessadas pelo módulo `admin` e pelo papel de administrador da plataforma.

## 6. Interface de conector

```go
type Connector interface {
    Kind() string                                     // "fortigate", "zabbix", "snmpv3"...
    Test(ctx context.Context, cfg Config) error
    Discover(ctx context.Context, cfg Config) ([]Asset, error)
    Collect(ctx context.Context, cfg Config, since time.Time) (Batch, error)
    Execute(ctx context.Context, cfg Config, action Action) (Result, error) // só ações permitidas
}
```

O trecho acima é uma ilustração do contrato. O código real só será escrito depois da aprovação da Fase 0.

- Os conectores rodam no coletor da empresa. Cada conector declara os destinos que pode alcançar. Endereços fora das redes cadastradas da empresa são recusados, o que impede SSRF entre empresas.
- Começam em modo leitura. `Execute` fica desligado até a Fase 6, com permissão própria, confirmação e auditoria.
- Zabbix e Wazuh funcionam no modo misto: instância local do cliente, acessada pelo coletor, ou instância central, com separação por grupo de hosts e mapeamento explícito empresa-grupo.
- VirusTotal: conector previsto, desligado até haver contrato da API Premium.

## 7. Regras de acesso à rede

- **Web:** o firewall da VM e o servidor só aceitam origens da lista de redes da consultoria. O servidor confere o IP de origem real e não usa `X-Forwarded-For` vindo de fora do proxy local.
- **Apps:** só pelo gateway com TLS mútuo. Cada dispositivo é registrado, aprovado por um administrador e pode ser revogado. O servidor diferencia web e app pela porta e pelo certificado, nunca por cabeçalho.
- HTTPS também na rede local, com certificado de CA interna da consultoria ou ACME por DNS.
- Portal e API com `noindex`, sem analytics e com CSP, HSTS, `frame-ancestors 'none'` e CORS restrito.
