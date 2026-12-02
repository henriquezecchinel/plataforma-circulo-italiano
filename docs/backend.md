# Backend — contrato, segurança e decisões

## Contrato mantido

As rotas/tipos de `API_CONTRACT.md` são preservados, com arrays `{items:[]}` (inclusive vazios), IDs inteiros e datas `YYYY-MM-DD`. Erros API são `{error:"Mensagem em português"}`; 400 validação, 401 sessão, 403 origem, 404 recurso ausente, 405 método, 409 conflito/saldo, 429 rate limit e 500 falha interna sem SQL/stack. Nenhuma rota inexistente sob `/api` retorna HTML.

Detalhes adicionais para integração (sem renomear campos/rotas):

- **Origin obrigatório em POST/PUT/DELETE**, inclusive login e logout: exatamente o esquema e host/porta da aplicação ou `APP_ORIGIN` explícita. Browsers com fetch normal enviam esse cabeçalho; scripts/curl devem enviá-lo. Origin ausente, `null`, credenciais, caminho, host diferente ou `Sec-Fetch-Site: cross-site` são recusados. Não há CORS.
- `Content-Type: application/json`, corpo objeto até 32 KiB, somente um valor JSON e sem campos desconhecidos. Nem `id`, `status` de campanha nem `responsible_name` são aceitos em payloads que não os definem. Isso impede atribuição massiva e mantém autoria da sessão.
- Quantidade é número decimal positivo com até três casas, sem notação exponencial, até 1 bilhão por movimentação. `0.001` é o menor incremento. Unidade não é enviada nas movimentações: usa-se exclusivamente a unidade obrigatória do item, conforme contrato. Nome/categoria/unidade do item têm máximos de 150/100/30 caracteres.
- Datas reais entre 2000 e 2100; intervalos em ordem. Os filtros aceitam `page>=1` até 1.000.000 e `page_size` de 1 a 100 (padrão 20). Falhas não são silenciosamente normalizadas.
- Saída aceita finalidade ou ID de campanha **publicada**; rascunho/encerrada/ID ausente são inválidos. Entrada não aceita finalidade/campanha e saída não aceita doador. Observação até 2.000 caracteres; doador até 200; finalidade até 500. Registros contábeis não são editados/apagados por API ou SQL comum (triggers).
- Nome de voluntário até 150, contato até 200, disponibilidade até 500; contato/disponibilidade podem ficar vazios. Caso haja `@`, o contato deve ser endereço de e-mail válido. Criar sempre inicia `active`; PUT exige todos os campos e situação válida. Sem DELETE/conta nova.
- Campanha: título até 180, descrição até 5.000, local até 250, contato até 200, itens necessários até 2.000. Exige local ou contato. Estados `draft → published → closed`; não reabre campanha encerrada, não encerra rascunho nem reedita encerrada. Rascunho expirado não pode ser publicado. Editar uma campanha publicada mantém seu estado. O calendário não fecha automaticamente publicações; somente `close` as retira da API pública.

## Componentes e persistência

`internal/config` valida flags/ambiente; `db` abre arquivo regular, configura WAL/foreign keys/busy_timeout 5.000 ms e aplica SQL embutido por versão/transação. Pool com uma conexão evita competição interna de escritores; não dá suporte a escala horizontal. `models` define DTOs e parser decimal; `services` faz regras/SQL parametrizado; `handlers` faz HTTP, origem, cookies, autorização e serving Angular. `cmd/plataforma` gerencia sinais, timeouts e CLI.

Saldo usa `INTEGER balance_milli` e ledger `quantity_milli`; nenhum cálculo de estoque é realizado sobre floats. O parser decimal extrai dígitos diretamente para inteiro. JSON de saída converte para números de apresentação; clientes não são autoridade de saldo. O limite de saldo interno é 9.000.000.000.000.000 milésimos (com guarda de overflow); quantidades não são somadas entre unidades.

A atualização de saldo e INSERT de movimento compartilham transação. A saída usa `UPDATE ... WHERE balance_milli >= quantidade` e verifica linhas afetadas. Qualquer erro subsequente, inclusive chave estrangeira, faz rollback. Os testes exercitam 50 concorrentes contra saldo de 10 e 10 clientes HTTP contra saldo de 3, verificando sucessos exatos, conflitos e saldo zero. Histórico faz COUNT/página em snapshot; dashboard lê métricas/recentes em snapshot. Filtros nunca recalculam o saldo atual.

## Autenticação e privacidade

- Bcrypt custo padrão 10 com sal individual; senha somente no stdin local ou POST TLS, nunca na linha de comando, banco em claro ou log. Sem cadastro público. Login inválido usa mensagem genérica e hash dummy para conta inexistente.
- Token aleatório de 32 bytes (`crypto/rand`, Base64 URL) só no cookie. Banco guarda SHA-256, usuário, criação e expiração absoluta de 8h. Cookies HttpOnly, SameSite=Strict, Path=/, Secure em TLS ou flag. Sem localStorage.
- Login substitui/revoga cookie anterior; logout remove sessão persistida. Expiração e `users.active` são verificados no backend em cada endpoint privado. No máximo 100 sessões por conta; limpeza de expiradas na emissão. `revoke-user` invalida todas da conta. Restore não revive cookies porque limpa sessões restauradas.
- Login: 20 tentativas por IP de conexão em 15min, resposta 429 com Retry-After; mapa limitado a 10.000 IPs. Não confia em `X-Forwarded-For`. Rate limit não persiste em restart nem é distribuído; não há promessa de proteção completa contra abuso/DoS.
- `PublicCampaign` é tipo separado, com whitelist `id,title,description,start_date,end_date,location,contact,needed_items,status`; consulta parametrizada filtra `status='published'`. Nenhum endpoint público expõe saldo, movimentação, sessão, conta, voluntário ou doador. Contato/local são conteúdo que o operador decidiu publicar na campanha, não cadastro de voluntário.
- Logs HTTP não incluem URL/payload/token/doador/contato; falhas inesperadas têm mensagem genérica. Não há analytics ou chamadas runtime externas. Respostas API usam `no-store`, nosniff, CSP local, frame denial e política de referrer restrita.

## Arquivos estáticos

Somente a raiz Angular configurada; `.env`, segmentos ocultos, extensões de código/DB/source map e symlinks para fora da raiz não são servidos. Assets conhecidos (HTML/JS/CSS/imagem/fonte/webmanifest) podem ser servidos. Arquivo de asset inexistente é 404; apenas rota sem extensão tem fallback para `index.html`. Ausência do frontend retorna 503 claro, não uma interface fake. Não definir frontend como diretório de dados. A CSP permite scripts locais e os estilos inline necessários ao Angular.

## Backup e limites

Backup `VACUUM INTO ?` parametriza o nome do arquivo, valida integridade/schema e publica por link sem overwrite. Retenção se aplica só a nomes automáticos com datas válidas; manual não é apagado. Restore exige destino novo, testa SQLite e chaves estrangeiras, mantém original. Os detalhes operacionais/limites estão no README. Nenhum comando usa shell montado com dados de usuário.

Não há migração descendente, multi-tenant, gestão web de contas, histórico de versões de campanha, notificações externas ou criptografia de backup. A operação e a retenção de dados ficam a cargo do administrador da instalação.
