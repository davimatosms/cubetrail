-- Uma única linha: as configurações são lidas e salvas em conjunto.
CREATE TABLE settings (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    content TEXT NOT NULL
) STRICT;
