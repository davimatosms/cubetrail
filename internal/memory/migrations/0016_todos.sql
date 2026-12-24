-- Passos do trabalho em andamento, em JSON: a lista é sempre trocada inteira.
ALTER TABLE threads ADD COLUMN todos TEXT NOT NULL DEFAULT '[]';
