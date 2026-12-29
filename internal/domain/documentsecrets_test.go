package domain

import (
	"strings"
	"testing"
	"time"
)

func TestHideDocumentSecrets(t *testing.T) {
	const secret = "Zx81aB" + "77qwert0099"
	for _, text := range []string{
		"API_KEY=" + secret,
		"- password: " + secret,
		"- **Password:** " + secret,
		"- `api_key`: `" + secret + "`",
		"A senha: " + secret,
		`{"client_secret": "` + secret + `"}`,
		"deploy --token " + secret + " --force",
		"Authorization: Bearer " + secret,
		"token: Bearer " + secret,
		"Authorization: Basic " + secret + "==",
		"git clone https://me:" + secret + "@example.com/a.git",
		"use sk-" + secret,
		"-----BEGIN PRIVATE KEY-----\n" + secret + "\n-----END PRIVATE KEY-----",
	} {
		hidden, count := HideDocumentSecrets(text)
		if strings.Contains(hidden, secret[:6]) || count != 1 {
			t.Errorf("%q became %q, with %d hidden", text, hidden, count)
		}
		if again, count := HideDocumentSecrets(hidden); again != hidden || count != 1 {
			t.Errorf("%q changed again to %q, with %d hidden", hidden, again, count)
		}
	}
	for _, text := range []string{
		"The token limit is 8 steps.", "Basic knowledge of Go.", "The bearer authentication is ready.",
		"### Token:\n- counts the usage", "deploy --token --force", "https://example.com/a:b", "password reset works",
	} {
		if hidden, count := HideDocumentSecrets(text); hidden != text || count != 0 {
			t.Errorf("%q became %q, with %d hidden", text, hidden, count)
		}
	}
}

func TestHideDocumentSecretsFindsWhereTheValueEnds(t *testing.T) {
	for text, expected := range map[string]string{
		"postgres://me:p@ss81word@host/db":                "postgres://me:[hidden]@host/db",
		"postgres://me@corp:p@ss81word@host/db":           "postgres://me@corp:[hidden]@host/db",
		"postgres://me:[hidden]@ss81word@host/db":         "postgres://me:[hidden]@host/db",
		"https://a:Zx81@one.com/x https://b:aB77@two.com": "https://a:[hidden]@one.com/x https://b:[hidden]@two.com",

		"postgres://me:p@ss/81word@host/db":              "postgres://me:[hidden]@host/db",
		"postgres://a:Zx/81@one/x,postgres://b:aB@two/x": "postgres://a:[hidden]@one/x,postgres://b:[hidden]@two/x",
		"http://a://b:Zx81@one.com":                      "http://a://b:[hidden]@one.com",

		"a senha é Gato#Azul":                          "a senha é [hidden]",
		"A senha do banco de testes é `Zx81aB`.":       "A senha do banco de testes é `[hidden]`.",
		"The password is Zx81$aB, and it works":        "The password is [hidden] and it works",
		"the database password was \"Zx81 aB\" before": "the database password was [hidden] before",
		"senha do banco: Zx81aB":                       "senha do banco: [hidden]",
		"The password is: 48213377":                    "The password is: [hidden]",
		"chave de API: Zx81aB":                         "chave de API: [hidden]",
		"| API key | Zx81aB | prod |":                  "| API key | [hidden] | prod |",
		"| **Senha do banco** | `Zx81aB` |":            "| **Senha do banco** | `[hidden]` |",

		"password => Zx81aB":       "password => [hidden]",
		"'password' => 'Zx81 aB',": "'password' => [hidden],",
		"password := \"Zx81aB\"":   "password := [hidden]",
		"password:=Zx81aB":         "password:=[hidden]",

		"Authorization: Bearer abcdefghijkl":          "Authorization: Bearer [hidden]",
		"curl -H 'authorization: basic abcdefghijkl'": "curl -H 'authorization: basic [hidden]'",
		`{"Authorization": "Bearer abcdefghijkl"}`:    `{"Authorization": "Bearer [hidden]"}`,

		"pass: Zx81aB":       "pass: [hidden]",
		"PWD=Zx81aB":         "PWD=[hidden]",
		"DB_PASS=Zx81aB":     "DB_PASS=[hidden]",
		"db-pwd: Zx81aB":     "db-pwd: [hidden]",
		"run --pass Zx81 -v": "run --pass [hidden] -v",

		"password=Zx81;aB77qwert":        "password=[hidden]",
		"password=Zx81&aB77qwert":        "password=[hidden]",
		"password=Zx81|aB77qwert":        "password=[hidden]",
		"password=Zx81&&aB77qwert":       "password=[hidden]",
		"password=[hidden];aB77qwert":    "password=[hidden]",
		"login --password Zx81;aB77 --v": "login --password [hidden] --v",

		"API_KEY=Zx81; npm test":                    "API_KEY=[hidden]; npm test",
		"API_KEY=Zx81 && npm test | tee log":        "API_KEY=[hidden] && npm test | tee log",
		"API_KEY=Zx81&&npm test":                    "API_KEY=[hidden]&&npm test",
		"API_KEY=Zx81||./retry.sh":                  "API_KEY=[hidden]||./retry.sh",
		"https://a.com/?token=Zx81&page=2&sort=asc": "https://a.com/?token=[hidden]&page=2&sort=asc",
		"/?page=2&token=Zx81&api_key=aB77&sort=asc": "/?page=2&token=[hidden]&api_key=[hidden]&sort=asc",
		"Password=Zx81;Database=shop":               "Password=[hidden];Database=shop",
	} {
		hidden, count := HideDocumentSecrets(text)
		if hidden != expected || count != strings.Count(expected, hiddenSecret) {
			t.Errorf("%q became %q, with %d hidden", text, hidden, count)
		}
		if again, _ := HideDocumentSecrets(hidden); again != hidden {
			t.Errorf("%q changed again to %q", hidden, again)
		}
	}
	for _, text := range []string{
		"The password is required.", "a senha é obrigatória", "The token limit is 200000.", "token limit: 200000",
		"| Token limit | 200000 |", "| Password | required |", "echo password | base64", "the token page is https://example.com/a1",
		"The API key was removed in 9f86d08", "bypass=true", "bypass: yes", "compass: north", "the tests pass", "pass_through=true",
		"http://localhost:3000/a", "https://me@example.com:8080/a", "a=1;b=2 && c|d", "/?page=2&sort=asc",
		"https://example.com:8080/a@b", "http://[::1]:8080/a@b", "password =>", "password :=\n",
	} {
		if hidden, count := HideDocumentSecrets(text); hidden != text || count != 0 {
			t.Errorf("%q became %q, with %d hidden", text, hidden, count)
		}
	}
}

// The time must grow with the text, not with its square. The slow version took over a minute.
func TestHideDocumentSecretsIsFastWithLongTexts(t *testing.T) {
	const size, limit = 128 << 10, 10 * time.Second
	for _, part := range []string{
		"password a b c ", "password is a ", "| token ", "| token | a ",
		"token=a&", "token=a;", "PASSWORD=abc&&", "--token a&", "://a:b@", "://a:b/", "token=\"", "Authorization: Bearer ",
	} {
		start := time.Now()
		HideDocumentSecrets(strings.Repeat(part, size/len(part)))
		if spent := time.Since(start); spent > limit {
			t.Errorf("%q repeated took %s", part, spent)
		}
	}
}
