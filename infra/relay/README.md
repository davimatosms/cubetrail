# Acesso pelo celular (adormecido)

O código está pronto e testado, mas o CubeTrail não oferece o acesso: as rotas não existem, nada se conecta ao servidor de passagem e a seção não aparece em Settings.

Antes de acordar, para proteger quem instala o CubeTrail:

1. A página do celular vem de outro lugar, não do servidor de passagem. Hoje, quem o invade pode trocar a página e obter a chave do celular.
2. O navegador guarda a chave sem deixar que a página a copie.
3. Ações arriscadas só são aprovadas no computador, que avisa quando um celular conecta.
4. O servidor de passagem tem um limite total de conexões e não divide a máquina com outros sistemas.

Para acordar, mude `offersPhones` em `cmd/ade/main.go` e coloque `PhoneSection` de volta em `SettingsPage.tsx`.

## Como funciona

Converse e aprove pelo celular, de qualquer lugar, com o computador ligado e o CubeTrail aberto. Não é preciso instalar nada no celular.

1. Em Settings, na seção **Phone**, informe o endereço do servidor de passagem e escolha **Connect**.
2. Escolha **Show QR code** e aponte a câmera do celular para o código.
3. No celular, toque em **Pair**.

O celular lê as conversas, manda mensagens e responde aos pedidos, um de cada vez. Regras permanentes, configurações, agentes e apps ficam no computador. O CubeTrail continua fechado em `127.0.0.1`: é ele que liga para o servidor de passagem.

**O que o servidor de passagem vê.** As conversas passam cifradas, com uma chave que vai só no QR code. O servidor vê os endereços IP, os horários e o tamanho das mensagens. A página do celular também vem dele, então quem o controla poderia trocar a página e obter a chave: use um servidor seu ou de quem você confia.

Para ter o seu, compile a interface e rode o programa atrás de um proxy com HTTPS, que mantenha o cabeçalho `Host` e aceite WebSocket:

```sh
(cd web && npm ci && npm run build)
go build -o bin/relay ./cmd/relay
./bin/relay -addr 127.0.0.1:4830
```

Em `infra/relay/` há um serviço do systemd e um site do Nginx prontos para adaptar. Ele não guarda nada em disco. Para testar sem HTTPS, use `http://127.0.0.1:4830` no próprio computador.

**Com o Tailscale.** Quem já usa o [Tailscale](https://tailscale.com) pode dispensar o servidor de passagem: ligue **Use Tailscale instead**, escolha **Pair a phone** e digite o código no celular. Os celulares usam a porta seguinte à do programa, 4824. Nunca use o Tailscale Funnel com ela: ele é público.
