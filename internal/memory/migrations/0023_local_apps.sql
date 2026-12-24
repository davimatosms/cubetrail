-- App que roda neste computador: o comando que a pessoa revisou. Vazio quando o app tem endereço.
ALTER TABLE connections ADD COLUMN command TEXT NOT NULL DEFAULT '';
