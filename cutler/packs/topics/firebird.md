# Firebird — aprendizados transversais

Conhecimento sobre Firebird que vale para qualquer projeto que o utilize (isql, FireDAC, containers). Carregado sob demanda.

## isql via script (`-i`) NÃO commita por padrão

- Executar `isql -i arquivo.sql` com UPDATE/DELETE/INSERT **não persiste** as mudanças: ao fechar (`QUIT`), a transação é revertida se não houver `COMMIT` explícito.
- Sintoma clássico: um script de limpeza mostra contagens zeradas na última SELECT do mesmo arquivo, mas numa sessão seguinte os dados voltaram (rollback no `QUIT`).
- **Fix**: adicionar `COMMIT;` após cada statement destrutivo (ou `SET AUTODDL ON;` no início do script). Sempre verificar persistência numa sessão NOVA.
- (Verificado 2026-09-15: script de limpeza de dados revertido silenciosamente.)

## `isql` no container Docker Firebird (jacobalberty/firebird) não está no PATH

- `docker exec <container> isql` falha com `executable file not found in $PATH`.
- O binário está em `/usr/local/firebird/bin/isql`. Usar o caminho completo:
  `docker exec <container> /usr/local/firebird/bin/isql -user SYSDBA -password <pw> /firebird/data/<db>.fdb -ch WIN1252 -i /tmp/script.sql`
- O caminho do banco no container é `/firebird/data/` (volume montado em `/firebird`).

## PowerShell não suporta heredoc (`<<`) para stdin de processo nativo

- `docker exec ... -i /dev/stdin <<'EOF'` falha no PowerShell com `ParserError: Missing file specification`.
- **Fix**: gravar o SQL em arquivo (via Write tool para evitar interpolação de `$`), `docker cp` para o container e `docker exec ... -i /tmp/script.sql`.

## Firebird: `EAN = ''` não casa com NULL

- Em Firebird, `WHERE campo = ''` casa com string vazia mas **NÃO** com `NULL`. São estados distintos.
- Num ERP, produtos sem código de barras podem ter `''` (vazio) ou `NULL` — um `UPDATE ... WHERE EAN = ''` pode: (a) atualizar em massa todos os vazios, ou (b) não atualizar os NULL, silenciosamente.
- **Fix**: ao buscar produto por código, usar o código interno (`PRODUTO`) quando o EAN estiver vazio; nunca confiar em `WHERE EAN = ''`.

## Firebird: string right truncation (SQLSTATE 22001) é silenciosa em UPDATE não tratado

- Gravar valor maior que `VARCHAR(N)` lança `arithmetic exception, numeric overflow, or string truncation`. O `ExecSQL` do FireDAC pode lançar exceção ou falhar dependendo da config.
- **Fix**: normalizar formatos antes do UPDATE (ex.: remover máscara `17.053.01` → `1705301` para coluna `VARCHAR(7)`), e sempre verificar `RowsAffected` — o produto pode nunca ser atualizado sem erro visível.

## Backup via gbak pode demorar em banco grande

- `gbak -b` num `.fdb` de 1.2GB gera `.fbk` de ~500MB e pode exceder timeouts de 120s. Rodar com timeout maior ou em background e verificar o arquivo de saída.

## Docker `jacobalberty/firebird` 2.5: senha SYSDBA aleatória + criação de banco via entrypoint

- **A imagem gera senha SYSDBA aleatória no 1º boot e ignora `FIREBIRD_PASSWORD`**. A senha fica em `/firebird/etc/SYSDBA.password` (linha `ISC_PASSWD=...`) e é impressa no `docker logs` (`setting 'SYSDBA' password to '<pw>'`).
- `gsec -modify SYSDBA -pw X` pode atualizar uma security DB **diferente da que o servidor/isql usa** → não confiar no gsec para fixar credencial; usar o `ISC_PASSWD` extraído do arquivo.
- `isql -i script` com `CREATE DATABASE '/firebird/data/x.fdb' USER ... PASSWORD ...` falha com `SQLSTATE 28000 user and password not defined` mesmo com credencial correta. **Mecanismo nativo da imagem**: definir `FIREBIRD_DATABASE=x.fdb` no `docker run` — o entrypoint cria o banco (e usa `CONNECT employee` internamente). 
- Aplicar DDL depois: `docker exec <c> /usr/local/firebird/bin/isql -user SYSDBA -password <ISC_PASSWD> -ch WIN1252 /firebird/data/x.fdb -i ddl.sql` (conectar na DB existente + `-i` funciona). Lembrar `COMMIT;` no fim do script DDL (isql não commita por padrão).