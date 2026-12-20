# OpenBao

## O que é

O OpenBao é um **cofre de segredos para programas**. Ele guarda senhas, chaves de API e certificados de forma criptografada e entrega cada segredo só para quem tem permissão, registrando todo acesso.

É um projeto de código aberto (licença MPL-2.0), mantido pela Linux Foundation, nascido do HashiCorp Vault quando o Vault mudou para uma licença comercial. Os comandos são quase iguais aos do Vault: em vez de `vault`, usa-se `bao`.

## Comparação com o Bitwarden

| | Bitwarden | OpenBao |
|---|---|---|
| Quem usa | Pessoas, pelo navegador, app ou celular | Programas, por uma API (o servidor Argos) |
| Para que | Guardar e preencher senhas de pessoas | Entregar segredos a sistemas, com regras por caminho |
| Como abre | Senha mestra de cada usuário | Chaves de desbloqueio divididas entre pessoas (Shamir) |
| Permissões | Por coleção e organização | Por política: quem pode ler, gravar ou apagar em cada caminho |
| Registro | Log de eventos | Log de auditoria de cada pedido |

Os dois convivem. O **Bitwarden** é um bom lugar para **você** guardar as chaves de desbloqueio do OpenBao (veja abaixo). O **OpenBao** é onde o **Argos** guarda as credenciais das empresas, para que nenhum técnico precise vê-las: o Argos usa a credencial na hora do acesso e ela não aparece na tela.

## Como o Argos usa

- **Uma área por empresa.** Cada empresa tem seu namespace (`tenants/<id da empresa>`). Os segredos de uma empresa ficam separados dos de outra.
- **Área da plataforma.** Segredos do próprio Argos ficam em `platform`.
- **Acesso do servidor.** O servidor Argos entra no cofre com um AppRole chamado `argos-server`, que funciona como um usuário de programa. Ele tem duas partes, `role-id` e `secret-id`, guardadas na VM em `/etc/argos`, que só o root lê. O servidor pode ler e gravar segredos, mas não pode apagar o histórico nem mexer na configuração do cofre.
- **Validade.** O token do servidor vale 1 hora e é renovado sozinho. O `secret-id` vale **90 dias** e precisa ser trocado antes de vencer.
- **Auditoria.** Todo pedido ao cofre fica registrado em `/var/log/openbao/audit.log`. Os valores aparecem embaralhados (HMAC), nunca em texto puro.

## Selado e desbloqueado

O OpenBao guarda tudo criptografado no disco. Quando liga, ele fica **selado** (sealed): não lê nem entrega nada. Para abrir, é preciso **desbloquear** (unseal) com as chaves.

Na inicialização foram geradas **3 chaves**, e **2 delas** bastam para desbloquear. Esse é o esquema de Shamir: nenhuma chave sozinha abre o cofre, e perder uma chave não tranca você para fora.

O cofre volta a ficar selado sempre que o OpenBao reinicia, por exemplo depois de reiniciar a VM.

## Onde guardar as chaves

- Guarde as 3 chaves **fora da VM**, em lugares separados. Por exemplo: duas em itens diferentes do Bitwarden e uma impressa ou num pendrive guardado.
- Nunca coloque as chaves na VM, no repositório, em e-mail ou em chat, nem as cole em conversa com o Claude.
- **Se perder 2 das 3 chaves, o cofre não abre nunca mais** e os segredos se perdem. Não existe recuperação.
- O token root mostrado no `init` foi revogado e não serve mais. Não precisa guardar.

## Tarefas do dia a dia

Antes de qualquer comando `bao` na VM:

```sh
export BAO_ADDR=https://127.0.0.1:8200 BAO_CACERT=/usr/local/share/argos/openbao-ca.pem
```

| Situação | O que fazer |
|---|---|
| Ver se está selado | `bao status` (linha `Sealed`) |
| VM reiniciou | `bao operator unseal`, duas vezes, uma chave diferente em cada |
| Trocar o `secret-id` (a cada 90 dias; o atual vence por volta de 20/03/2027) | `sudo sh /opt/argos/deploy/openbao/regenerate-root.sh`. Pede 2 chaves três vezes e deixa o cofre desbloqueado no fim |

## O que não fazer

- Não reinicie o OpenBao sem estar com as chaves por perto: ele fica selado até alguém desbloquear.
- Não apague `/opt/openbao/data`: é onde ficam os segredos. Sem backup, não há volta.
- Não rode `bao operator init` de novo num cofre que já tem segredos.
- Não deixe nenhum token root ativo. Os scripts do Argos revogam o token root no fim.

## Arquivos

| Onde | O que é |
|---|---|
| `deploy/openbao/openbao.hcl` | Configuração do servidor (rede local, TLS, auditoria) |
| `deploy/openbao/setup-vm.sh` | Prepara a VM: certificados, permissões, rotação de log |
| `deploy/openbao/configure.sh` | Cria namespaces, política e AppRole, e grava as credenciais do servidor |
| `deploy/openbao/regenerate-root.sh` | Gera um token root temporário a partir das chaves e roda o `configure.sh` |
| `deploy/openbao/argos-server.hcl` | Política: o que o servidor Argos pode fazer no cofre |
| `internal/platform/vault/` | Código Go que o servidor usa para falar com o cofre |

Documentação oficial: https://openbao.org/docs/
