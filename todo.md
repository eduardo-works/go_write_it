# Todo

## `manuscript insert`**&#x20;— fluxo de implementação**

1\. **Validar os argumentos**

- Validar o ficheiro seleccionado e o novo título.
- Garantir que o contexto permite a inserção de manuscritos.

2\. **Validar o Git**

- Garantir que o repositório está limpo.
- Interromper a operação caso contrário.

3\. **Determinar o índice de inserção**

- Obter o índice do manuscrito seleccionado.
- Calcular o novo índice: seleccionado + 10.

4\. **Obter os manuscritos afectados**

- Seleccionar todos os registos com índice superior ao seleccionado, no mesmo contexto.
- Ordenar por índice decrescente e versão decrescente.

5\. **Preparar o plano de renomeação**

- Calcular os novos índices, nomes e caminhos.
- Validar a existência dos ficheiros e possíveis colisões.

6\. **Renomear os ficheiros**

- Executar as renomeações pela ordem estabelecida.
- Preservar títulos e versões.

7\. **Criar o novo ficheiro**

- Utilizar o índice de inserção, o novo título e a versão 01.

8\. **Actualizar a base de dados**

- Iniciar uma transacção.
- Actualizar os registos dos manuscritos deslocados.
- Inserir o registo do novo manuscrito.
- Executar o commit.

9\. **Tratar eventuais falhas**

- Fazer rollback da transacção, caso tenha sido iniciada.
- Informar o utilizador da necessidade de recuperar os ficheiros através do Git, caso tenham sido alterados.

**Regra fundamental:** nenhuma alteração física antes de validar todo o plano e nenhuma alteração na BD antes de concluir todas as operações físicas.
