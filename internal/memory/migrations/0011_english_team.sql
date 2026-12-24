-- O CubeTrail passou a falar inglês. Nomes e funções só mudam se ainda estão como foram
-- criados. O apelido muda sempre que está livre, porque dá nome à pasta e às instruções
-- padrão do agente: RenameInitialTeam move a pasta. O id não aparece na tela.
UPDATE agents SET role = 'Plans the solution and splits the work' WHERE id = 'arquiteto' AND role = 'Planeja a solução e divide o trabalho';
UPDATE agents SET role = 'Writes and changes the code' WHERE id = 'coder' AND role = 'Escreve e altera o código';
UPDATE agents SET role = 'Looks for mistakes before you approve' WHERE id = 'revisor' AND role = 'Procura erros antes de você aprovar';
UPDATE agents SET role = 'Runs tests, builds and releases' WHERE id = 'devops' AND role = 'Roda testes, builds e publicações';
UPDATE agents SET name = 'Architect' WHERE id = 'arquiteto' AND name = 'Arquiteto';
UPDATE agents SET name = 'Reviewer' WHERE id = 'revisor' AND name = 'Revisor';
UPDATE agents SET slug = 'architect'
WHERE id = 'arquiteto' AND slug = 'arquiteto' AND NOT EXISTS (SELECT 1 FROM agents WHERE slug = 'architect');
UPDATE agents SET slug = 'reviewer'
WHERE id = 'revisor' AND slug = 'revisor' AND NOT EXISTS (SELECT 1 FROM agents WHERE slug = 'reviewer');
