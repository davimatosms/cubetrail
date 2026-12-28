# Hooks

Um hook é um programa seu que roda antes ou depois de cada ação dos agentes. Crie em Settings ou, para um projeto, em `.cubetrail/hooks.json`:

```json
{"hooks": [{"moment": "before", "tool": "shell_exec", "command": "./scripts/confere.sh"}]}
```

O programa recebe um JSON na entrada padrão, com `moment`, `agent`, `tool`, `title`, `arguments`, `dir` e, depois da ação, `outcome`. Antes da ação, qualquer código de saída diferente de zero a bloqueia. Depois, o agente recebe a mensagem de erro. O limite é de um minuto.

Os seus hooks começam na sua pasta pessoal e têm o seu acesso: use o caminho completo e guarde o programa fora do projeto, onde um agente não o altera. Os do projeto só rodam depois que você confia no conteúdo do arquivo, e ficam presos à pasta como os comandos dos agentes. Se o arquivo mudar, nenhuma ação roda até você revisar.
