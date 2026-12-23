-- Dados opacos que o provedor precisa receber de volta, como o raciocínio assinado.
ALTER TABLE messages ADD COLUMN provider_state TEXT NOT NULL DEFAULT '';
