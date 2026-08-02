# estudo_go

## 001 - Básico

### 1 - Pacotes

Cada programa Go é composto de **PACOTES**.

Os programas começam a ser rodados pelo pacote **main**.

### 2 - Importações

Por convensão, o nome do pacote é o mesmo que o último elemento do caminho de importação.

Uma única declaração **import** pode importar múltiplos pacotes (Isso é uma boa prática).

### 3 - Exportações

Apenas nomes com a primeira letra em maiúsculo são exportados e, por consequência, apenas estes podem ser importados.

### 4 - Funções

Funções podem receber 0 ou mais argumentos. 

Em funções o tipo dos parâmetro que ela recebe é declarado logo aṕos o nome da variável.

```go
func add (x int, y int) ...
``` 

Caso dois ou mais parâmetros da função compartilhem o mesmo tipo é possível passar o tipo apenas no último (omitindo a declaração de todo o resto que vem antes)

```go
func add (x, y int) ...
```

Uma função pode retornar qualquer quantidade de resultados

```go
func ...
    return x, y
``` 

Os valores de retorno podem ser "nomeados" e caso isso seja feito, eles serão tratados como as variáveis definidas no topo da função. 

```go
func teste(...) (x, y, int) ...
```

Esses nomes devem ser usados para documentar o significado dos valores retornados.

A declaração de um **return** que não tenha nenhum argumento é conhecido como retorno "nu" e retorna os valores do 
"retorno nomeado". Retorno nu deve ser apenas utilizado em funções curtas, já que em longas pode atrapalhar a legibilidade.

```go
func teste(a int) (x, y, int) {
    x = a + 1
    y = a - 1

    return 
}
```

### 5 - Variáveis

A declaração de variáveis é feita através da palavra-chave **var** que declara uma lista de variáveis que devem receber seu tipo por último.

A declaração usando **var** pode ficar tanto em nível de pacote como de função.

```go
package main

var a, b, c int

func main() {
    var x, y, z bool
    ...
}
```

Dentro de funções é possível fazer um declaramento mais curto usando **:=**, o que omite a palavra-chave **var** e faz uma tipagem implicíta (baseado no valor que é atribuído). Fora de funções a declaração só pode ser feita usando palavras-chave.

```go
func ... {
    x := 5
}
```

Os tipos básicos em GO são os seguintes:

- bool;
- string;
- int, int8, int16, int32, int64;
- uint, uint8, uint16, uint32, uint64, uintptr;
- byte (um alias de uint8);
- rune (um alias de int32, ponto de código UNICODE);
- float32, float64;
- complex64, complex128;

As variáveis podem ser declaradas em bloco, usando apenas um var.

```go
def ... {
    var (
        a: bool         = false
        b: uint64       = 1<<64 - 1
        c: complex 128  = cmplx.Sqrt(-5 + 12i)
    )
}
```

Os tipos int, uint e uintptr são de tamanhos de acordo com o sistema (32-bits ou 64-bits).

Sempre que for necessário usar um valor int, usar o tipo int a não ser que exista algum motivo específico para que algum dos outros tipos seja utilizado. 

Variáveis declarados sem um valor inicial explícito recebem o valor zero que é:

- 0 para tipos numéricos;
- false para tipo booleano;
- "" para strings;

Para converter valores se usa a expressão **T(v)** que converte o valor **v** para o tipo **T**.

```go
def ... {
    var a int = 42
    var b float64 = float64(a)
    var c uint = uint(b)
}

def ... {
    var x := 42
    var y := float64(x)
    var z := uint(y)
}
```

Quando não especificado, a tipo da varíavel é determinado pelo elemento do lado direito.

```go
def ... {
    var x int
    y := x // y -> int
}

def ... {
    a := 42           // int
    b := 3.142        // float64
    c := 0.867 + 0.5i // complex128
}
```

### 6 - Constantes

Constantes são declaradas usando a palavra-chave **const**, não podendo ser declaradas com a síntaxe :=,  e podem ser dos tipos:
- character;
- string;
- boolean;
- numeric;

### 7 - Loops

Go tem apenas um constructo de looping, sendo este o **for**. O constructo **for** é composto por 3 componentes, todos separados por ponto e vírgula, não necessitando estar entre parêntesis:
-  **instrução inicial** (opcional): 
    - executada antes da primeira iteração;
    - onde são declaradas variáveis que só existem no contexto do for;
-  **expressão de condição** (opcional): 
    - condição avaliada antes de cada iteração;
    - o loop ocorrerá enquanto a condição não for false;
-  **pós-instrução** (opcional): 
    - executada ao fim de cada iteração;

```go
// instrução inicial; expressão de condição; pós-instrução

def ... {
    y := 0
    for x := 0; x < 10; x++ {
        y += x
    }
}

// ou

def ... {
    x := 0
    for ; x < 10; {
        x += 1
    }
}

// ou

def ... {
    x := 0
    for x < 10 {
        x += 1
    }
}

// ou

def ... {
    x := 0
    for {   // -> loop infinito
        x += 1
    }
}
```

### 8 - Condicionais

A declaração **if** não precisa de parêntesis. Ela pode receber uma instrução inicial assim como o **for**. Ela pode ser seguida de um **else**, uma condição que ocorre caso a caso a condição do **if** não seja atendida. Variáveis do contexto de **if** também estão disponíveis no contexto de **else**

```go
def ... {
    if x < 0 {
        return x
    }

    if y := 0; y < 1 {
        return y
    }

    if z := 0: z > 0 {
        return z
    } else {
        return z + 1
    }
}
```

A declaração **switch** é uma maneira de declarar uma sequência de **if** e **elses**. 

Ele roda apenas o **case** que atende o caso e não precisa de um **break** para cada um, dado que isso é providenciado automaticamente. Os **cases** são avaliados de cima para baixo.

O switch também pode receber uma **instrução inicial**, assim como o **for** e o **if**.

```go
func ... {
    var a = "teste"

    switch a {
        case "a":
            ...
        case "b":
            ...
        default:
            ...
    }
}
```

Um **switch** não precisa necessariamente de uma condição declarada (nesse caso, é equivalente a um **switch** true).

```go

def func ... {
    horaAtual := time.Now()

    switch { // -> switch true {
        case horaAtual() < 12:
            ...
        case ...:
            ...
        default:
            ...
    }
}

```

A declaração **defer** adia a execução de uma função até o final do retorno da mesma. Os argumentos em si são avaliados no momento, mas a execução é adiada

```go
def ... {
    defer fmt.Println("Z")

    fmt.Println("A")
}
```

Ao usar a palavra-chave **defer** a função é colocada em uma pilha (**Stack, LIFO**)