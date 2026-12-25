# Migrações da base de dados

As migrações desta pasta são aditivas e não eliminam nem recriam dados.
O runner localizado em `cmd/migrate` usa `database/sql` e a configuração
`config.toml`, lê os ficheiros por ordem do nome e regista uma migração
como aplicada apenas depois de todas as instruções desse ficheiro serem
executadas sem erro.

Se uma migração falhar parcialmente, não é registada. As migrações usam
`CREATE TABLE IF NOT EXISTS`, pelo que podem ser executadas novamente após
resolver o motivo da falha. Qualquer instrução já concluída é segura para
repetir.

## Runner local

Na raiz do projeto:

```sh
go run ./cmd/migrate status
go run ./cmd/migrate dry-run
go run ./cmd/migrate up
```

O runner não imprime credenciais. `up` cria/bootstrap a tabela
`schema_migrations` se necessário.

## Instalação nova

1. Criar a base e aplicar `src/seeds/database.sql`, que contém o schema
   principal, `profile` e `user_preferences`.
2. Executar o runner e confirmar o estado:

```sh
go run ./cmd/migrate status
```

Em bases criadas pelo seed, as migrações 001/002 podem aparecer pendentes
para o runner porque o seed não grava `schema_migrations`. Executar `up`
é seguro devido a `CREATE TABLE IF NOT EXISTS`; o runner passa a registrar
as versões.

## Base existente

Execute o runner contra a base já existente. Não apaga nem recria dados.
Antes de aplicar num ambiente partilhado, confirme com:

```sql
SHOW TABLES;
SHOW CREATE TABLE users;
SHOW CREATE TABLE profile;
SHOW CREATE TABLE user_preferences;
```

O runner recupera falhas parciais apenas se os erros puderem ser resolvidos
e as migrações forem idempotentes. Um erro estrutural numa tabela existente
(por exemplo, uma coluna em falta ou constraint diferente) não é corrigido
automaticamente; deve ser analisado manualmente.

## Aplicação manual na TiDB Cloud

No SQL Editor da TiDB Cloud, selecione a base correta e execute os ficheiros
nesta ordem.

### 1. Criar a tabela de controlo

Execute o conteúdo de `migrations/000_schema_migrations.sql` e depois:

```sql
INSERT IGNORE INTO schema_migrations (version) VALUES ('000_schema_migrations');
```

### 2. Criar profile

Execute o conteúdo de `migrations/001_create_profile.sql` e depois:

```sql
INSERT IGNORE INTO schema_migrations (version) VALUES ('001_create_profile');
```

### 3. Criar user_preferences

Execute o conteúdo de `migrations/002_create_user_preferences.sql` e depois:

```sql
INSERT IGNORE INTO schema_migrations (version) VALUES ('002_create_user_preferences');
```

Confirme:

```sql
SELECT version, applied_at
FROM schema_migrations
ORDER BY version;

SHOW CREATE TABLE profile;
SHOW CREATE TABLE user_preferences;
```

Não execute migrações automaticamente na produção a partir do arranque da
aplicação. A aplicação assume que as migrações foram aplicadas manualmente
antes do deploy.
