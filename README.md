# Plataforma Círculo Italiano

Aplicação web para registrar doações, acompanhar o estoque, organizar voluntários e divulgar campanhas. A área de gestão exige login. As campanhas publicadas podem ser consultadas sem conta. O servidor Go entrega a API e a interface Angular no mesmo endereço. Os dados ficam em SQLite.

## Instalação local

Instale **Git**, **Go 1.22.2 ou mais recente** e uma versão do **Node.js** compatível com o Angular do projeto (`^22.22.3`, `^24.15.0` ou `>=26.0.0`), com npm. A primeira compilação precisa baixar as dependências de Go e npm.

Clone o repositório usando o endereço exibido no botão **Code** do GitHub. Substitua `URL_DO_REPOSITORIO` no comando abaixo.

```sh
git clone "URL_DO_REPOSITORIO" plataforma-circulo-italiano
cd plataforma-circulo-italiano
```

O primeiro acesso começa com uma base vazia. Escolha um nome de usuário sem espaços e uma senha de 12 a 72 bytes para criar a conta de responsável. O nome de usuário também será usado como nome de exibição, e a senha será digitada sem aparecer na tela.

### Windows (Windows PowerShell 5.1 ou PowerShell 7)

```powershell
Push-Location web
try {
    npm.cmd ci
    npm.cmd run build
} finally {
    Pop-Location
}
New-Item -ItemType Directory -Force bin | Out-Null
go build -o bin/plataforma.exe ./cmd/plataforma

& {
    $OutputEncoding = [System.Text.UTF8Encoding]::new($false)
    $usuario = Read-Host 'Nome de usuário do responsável'
    $senha = Read-Host 'Senha do responsável (12 a 72 bytes)' -AsSecureString
    try {
        ([System.Net.NetworkCredential]::new('', $senha)).Password |
            .\bin\plataforma.exe create-user --username $usuario --name $usuario
        if ($LASTEXITCODE -ne 0) { throw 'Não foi possível criar a conta.' }
    } finally {
        $senha.Dispose()
    }
}

.\bin\plataforma.exe serve
```

### Linux e macOS (Bash)

```bash
bash scripts/build.sh

(
    read -r -p 'Nome de usuário do responsável: ' usuario || exit 1
    read -r -s -p 'Senha do responsável (12 a 72 bytes): ' senha || exit 1
    printf '\n'
    printf '%s' "$senha" | ./bin/plataforma create-user --username "$usuario" --name "$usuario"
) && bash scripts/run.sh
```

Abra [http://127.0.0.1:8103](http://127.0.0.1:8103), selecione **Acesso responsável** e entre com o usuário e a senha que você escolheu. Em **Doações e destinações**, selecione **Cadastrar item** e registre a primeira entrada. Use **Estoque e histórico** para conferir o saldo. **Voluntários** e **Campanhas** têm cadastros próprios. Uma campanha aparece na página pública depois que um responsável a publica. Use **Ctrl+C** para encerrar o servidor.

## Configuração

Execute a partir da raiz do projeto. Use o mesmo caminho de banco ao criar contas, iniciar o servidor e gerar backups.

| Variável | Padrão | Finalidade |
| --- | --- | --- |
| `APP_ADDR` | `127.0.0.1:8103` | Endereço e porta de escuta |
| `APP_DB` | `data/plataforma.sqlite` | Caminho da base SQLite |
| `APP_FRONTEND` | `web/dist/browser` | Interface compilada |
| `APP_BACKUP_DIR` | `backups` | Diretório para backups |
| `APP_ORIGIN` | Origem da requisição | Origem HTTPS canônica quando configurada, incluindo porta se necessário |
| `APP_TLS_CERT` e `APP_TLS_KEY` | Vazios | Caminhos do certificado e da chave para TLS no servidor Go |
| `APP_SECURE_COOKIE` | `false` | Use `true` com TLS terminado em proxy. O TLS direto já ativa o atributo Secure |

As opções também podem ser passadas como flags. Use `serve --help` para consultar a lista. Para disponibilizar a aplicação em rede, configure HTTPS e mantenha o banco, os backups e as chaves fora da pasta servida pelo frontend. Guarde a base SQLite e as cópias em diretórios com acesso restrito.

## Backup e restauração

O servidor grava backups diários enquanto está em execução e retém os sete automáticos mais recentes. Os backups são arquivos SQLite sem criptografia. Para gerar uma cópia manual ou restaurar para um arquivo novo, execute:

```bash
./bin/plataforma backup --db data/plataforma.sqlite --backup-dir backups
./bin/plataforma restore --from "CAMINHO_DA_COPIA" --to data/recuperado.sqlite
```

No Windows, use `.\bin\plataforma.exe` nos mesmos comandos. Após uma restauração, inicie o servidor com `--db data/recuperado.sqlite`. As sessões serão renovadas no próximo login.

## Desenvolvimento

```sh
go test ./...
go vet ./...
```

O [contrato da API](API_CONTRACT.md) descreve os endpoints. O [guia em PDF](web/public/manual-circulo-italiano.pdf) também pode ser aberto no menu **Como participar** ou em **Guia de uso**. O conteúdo do guia está em [docs/manual-publico.json](docs/manual-publico.json) e pode ser recompilado com Python 3:

```sh
python -m pip install -r docs/requirements-manual.txt
python scripts/gerar-manual-publico.py
```
