# Contrato entre backend e frontend

Todas respostas JSON; fetch same-origin com credentials same-origin, Content-Type application/json em POST/PUT. Erro {"error":"Mensagem em português"}. Array envelopes {"items":[...]}; nomes snake_case. IDs inteiros; quantidades numéricas positivas, exibição pt-BR. Datas YYYY-MM-DD. Status exact abaixo. Retornos de criação200/201; validação400; semlogin401; origin indevida403; não encontrado404; saldo insuficiente409.

## Autenticação/meta
- GET /api/health -> {status:"ok"}
- GET /api/meta -> {name:string,version:string,notice:string}
- POST /api/auth/login {username,password} -> {user:{id,name,username}} e cookie
- GET /api/auth/me -> {user:{id,name,username}} ou401
- POST /api/auth/logout {} -> {ok:true}, revoga sessão
- A interface pública está em /campanhas (ou /) e /guia. Use /entrar para autenticar e acessar /admin.

## Dashboard (privado)
GET /api/dashboard -> {active_volunteers:number,published_campaigns:number,items_in_stock:number,movements_count:number,recent_movements:Movement[]}

## Item / estoque (privado)
Item={id,name,category,unit,balance:number}. Unidade vinculada ao item, não somar unidades diferentes.
- GET /api/items -> {items:Item[]}
- POST /api/items {name,category,unit} -> Item
- GET /api/stock?category=&q= -> {items:Item[]}

## Movimentações (privado)
Movement={id,type:"entry"|"exit",item_id,item_name,category,quantity:number,unit,date,donor:string,notes:string,purpose:string,campaign_id:number|null,campaign_title:string,responsible_name:string,created_at:string}
- GET /api/movements?from=&to=&category=&item_id=&type=&page=1&page_size=20 -> {items:Movement[],total:number,page:number,page_size:number}
- POST /api/movements {type,item_id,quantity,date,donor?,notes?,purpose?,campaign_id?:number|null} -> Movement
- Entrada admite doador anônimo; saída exige purpose não vazio OU campanha válida. Sessão determina responsável. Saldo atual não depende do filtro de histórico. Não editar/apagar movimentações.

## Voluntários (privado)
Volunteer={id,name,contact,availability,status:"active"|"inactive"}
- GET /api/volunteers?q=&status= -> {items:Volunteer[]}
- POST /api/volunteers {name,contact,availability} -> Volunteer (ativo)
- PUT /api/volunteers/{id} {name,contact,availability,status} -> Volunteer
- Modal obrigatório para inativação; criação nunca cria conta de login.

## Campanhas
Campaign={id,title,description,start_date,end_date,location,contact,needed_items:string,status:"draft"|"published"|"closed"}
- GET /api/campaigns (privado) -> {items:Campaign[]}
- POST /api/campaigns {title,description,start_date,end_date,location,contact,needed_items} -> Campaign (draft)
- PUT /api/campaigns/{id} {title,description,start_date,end_date,location,contact,needed_items} -> Campaign
- POST /api/campaigns/{id}/publish {} -> Campaign
- POST /api/campaigns/{id}/close {} -> Campaign; confirmar no frontend
- GET /api/public/campaigns (sem login) -> {items:PublicCampaign[]} somente statuspublished. PublicCampaign usa whitelist id,title,description,start_date,end_date,location,contact,needed_items,status (sem campos internos; status opcional se semprepublished).
