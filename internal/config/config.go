package config

import (
	"errors"
	"flag"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	Command, Addr, DB, Frontend, BackupDir, Cert, Key, Origin, From, To, Username, Name string
	SecureCookie                                                                        bool
}

func Parse(args []string, out io.Writer) (Config, error) {
	c := Config{Command: "serve"}
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		c.Command = args[0]
		args = args[1:]
	}
	switch c.Command {
	case "serve", "backup", "restore", "create-user", "revoke-user", "health", "config":
	default:
		return c, errors.New("comando inválido: serve, backup, restore, create-user, revoke-user, health ou config")
	}
	env := func(k, d string) string {
		if v, ok := os.LookupEnv(k); ok {
			return v
		}
		return d
	}
	secure, err := strconv.ParseBool(env("APP_SECURE_COOKIE", "false"))
	if err != nil {
		return c, errors.New("APP_SECURE_COOKIE deve ser true ou false")
	}
	f := flag.NewFlagSet("plataforma "+c.Command, flag.ContinueOnError)
	f.SetOutput(out)
	f.StringVar(&c.Addr, "addr", env("APP_ADDR", "127.0.0.1:8103"), "endereço HTTP de escuta")
	f.StringVar(&c.DB, "db", env("APP_DB", "data/plataforma.sqlite"), "caminho SQLite")
	f.StringVar(&c.Frontend, "frontend", env("APP_FRONTEND", "web/dist/browser"), "diretório do Angular compilado")
	f.StringVar(&c.BackupDir, "backup-dir", env("APP_BACKUP_DIR", "backups"), "diretório de backup diário, retenção 7")
	f.StringVar(&c.Cert, "cert", env("APP_TLS_CERT", ""), "certificado TLS PEM")
	f.StringVar(&c.Key, "key", env("APP_TLS_KEY", ""), "chave TLS PEM")
	f.StringVar(&c.Origin, "origin", env("APP_ORIGIN", ""), "origem canônica opcional, ex. https://host:porta")
	f.BoolVar(&c.SecureCookie, "secure-cookie", secure, "exigir cookie Secure (TLS ativa automaticamente)")
	f.StringVar(&c.From, "from", "", "backup de origem para restore")
	f.StringVar(&c.To, "to", "", "novo destino para restore (nunca sobrescreve)")
	f.StringVar(&c.Username, "username", "", "usuário autorizado para create-user/revoke-user")
	f.StringVar(&c.Name, "name", "", "nome do responsável para create-user")
	if err = f.Parse(args); err != nil {
		return c, err
	}
	if f.NArg() != 0 {
		return c, errors.New("argumentos posicionais inesperados")
	}
	if _, _, err = net.SplitHostPort(c.Addr); err != nil {
		return c, errors.New("APP_ADDR/--addr deve ter host:porta")
	}
	if c.DB == "" || c.Frontend == "" || c.BackupDir == "" {
		return c, errors.New("caminhos de banco, frontend e backup são obrigatórios")
	}
	if (c.Cert == "") != (c.Key == "") {
		return c, errors.New("informe certificado e chave TLS juntos")
	}
	if c.Origin != "" {
		u, e := url.Parse(c.Origin)
		if e != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return c, errors.New("origem deve ser http(s)://host[:porta], sem caminho")
		}
	}
	if c.Command == "restore" && (c.From == "" || c.To == "") {
		return c, errors.New("restore exige --from e --to")
	}
	return c, nil
}
