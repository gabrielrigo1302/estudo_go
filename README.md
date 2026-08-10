# estudo_go

## 001 - Básico

### 1 - Pacotes

Cada programa Go é composto de **PACOTES**.

Os programas começam a ser rodados pelo pacote **Main**.

### 2 - Importações

Por convensão, o nome do pacote é o mesmo que o último elemento do caminho de importação.

Uma única declaração **Import** pode importar múltiplos pacotes (Isso é uma boa prática).

### 3 - Exportações

Apenas nomes com a primeira letra em maiúsculo são exportados e, por consequência, apenas estes podem ser importados.

### 4 - Funções

Funções podem receber 0 ou mais argumentos. 

Em funções o **Tipo** dos parâmetro que ela recebe é declarado logo aṕos o nome da variável.

```go
func add (x int, y int) ...
``` 

Caso dois ou mais parâmetros da função compartilhem o mesmo **Tipo** é possível passar o **Tipo** apenas no último (omitindo a declaração de todo o resto que vem antes)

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

A declaração de um **Return** que não tenha nenhum argumento é conhecido como retorno "nu" e retorna os valores do 
"retorno nomeado". Retorno nu deve ser apenas utilizado em funções curtas, já que em longas pode atrapalhar a legibilidade.

```go
func teste(a int) (x, y, int) {
    x = a + 1
    y = a - 1

    return 
}
```

Funções também são valores, então podem ser passadas como argumentos, retornadas e tratadas de qualquer maneira que um valor poderia ser utilizado.

Funções também podem ser **Clousures** que são funções valor que referênciam valores de fora de seu corpo, estando vinculadas a elas.


```go
func adder() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

func main() {
    // cada sum de cada adder é uma variável diferente
    // adder é uma Clousure
	pos, neg := adder(), adder() 
	for i := 0; i < 10; i++ {
		fmt.Println(
			pos(i),
			neg(-2*i),
		)
	}
}
```

### 5 - Variáveis

A declaração de variáveis é feita através da palavra-chave **Var** que declara uma lista de variáveis que devem receber seu **Tipo** por último.

A declaração usando **Var** pode ficar tanto em nível de pacote como de função.

```go
package main

var a, b, c int

func main() {
    var x, y, z bool
    ...
}
```

Dentro de funções é possível fazer um declaramento mais curto usando **:=**, o que omite a palavra-chave **Var** e faz uma tipagem implicíta (baseado no valor que é atribuído). Fora de funções a declaração só pode ser feita usando palavras-chave.

```go
func ... {
    x := 5
}
```

Os **Tipos** básicos em Go são os seguintes:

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

Os **Tipos** int, uint e uintptr são de tamanhos de acordo com o sistema (32-bits ou 64-bits).

Sempre que for necessário usar um valor int, usar o **Tipo** int a não ser que exista algum motivo específico para que algum dos outros **Tipos** seja utilizado. 

Variáveis declarados sem um valor inicial explícito recebem o valor zero que é:

- 0 para **Tipos** numéricos;
- false para **Tipo** booleano;
- "" para strings;

Para converter valores se usa a expressão **T(v)** que converte o valor **v** para o **Tipo** **T**.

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

Quando não especificado, a **Tipo** da varíavel é determinado pelo elemento do lado direito.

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

Constantes são declaradas usando a palavra-chave **Const**, não podendo ser declaradas com a síntaxe :=,  e podem ser dos **Tipos**:
- character;
- string;
- boolean;
- numeric;

### 7 - Loops

Go tem apenas um constructo de looping, sendo este o **For**. O constructo **For** é composto por 3 componentes, todos separados por ponto e vírgula, não necessitando estar entre parêntesis:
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

A declaração **If** não precisa de parêntesis. Ela pode receber uma instrução inicial assim como o **For**. Ela pode ser seguida de um **Else**, uma condição que ocorre caso a caso a condição do **if** não seja atendida. Variáveis do contexto de **If** também estão disponíveis no contexto de **Else**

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

A declaração **Switch** é uma maneira de declarar uma sequência de **If** e **Elses**. 

Ele roda apenas o **Case** que atende o caso e não precisa de um **Break** para cada um, dado que isso é providenciado automaticamente. Os **Cases** são avaliados de cima para baixo.

O switch também pode receber uma **instrução inicial**, assim como o **For** e o **If**.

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

Um **Switch** não precisa necessariamente de uma condição declarada (nesse caso, é equivalente a um **Switch** true).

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

A declaração **Defer** adia a execução de uma função até o final do retorno da mesma. Os argumentos em si são avaliados no momento, mas a execução é adiada

```go
def ... {
    defer fmt.Println("Z")

    fmt.Println("A")
}
```

Ao usar a palavra-chave **Defer** a função é colocada em uma pilha (**Stack, LIFO**)

### 9 - Ponteiros

Go tem ponteiros, que são estruturas que armazenam o endereço da memória para um valor.

O **Tipo** *T é um ponteiro para um valor **T** e o valor zero de um ponteiro é **nil**, o **Método** será chamado com um **nil Receiver**..

O operador **&** (&a) gera um ponteiro que aponta para o endereço de memória de um operando.

O operador * (*b) acessa o valor salvo no endereço de memória de um ponteiro.

Resumindo:
- o operador **&** retorna o endereço de memória;
- o operador * retorna o valor;

```go
import (
	"fmt"
)

func main() {
	inteiro := 1        // -> um inteiro
	var ponteiro *int   // -> um ponteiro para armazenar endereço de memória de valores inteiros
    ponteiro = &inteiro // -> armazena o endereço de memória de "inteiro" em "ponteiro"
	*ponteiro = 2       // -> altera o valor de "inteiro" através de "ponteiro"
}
```

### 10 - Structs

**Structs** são coleções de campos e seus campos são acessados usando **.**.

```go
type Vertice struct {
    X int
    Y int
}

fun main() {
    v := Vertice{1, 2}
    fmt.Println(v)

    v.X = 4

    fmt.Println(v.X)
}
```

Os campos de uma **Struct** podem ser acessados através de ponteiro, tendo inclusive uma notação que omite o * para tornar mais fácil o acesso.

```go
type Vertice struct {
    X int
    Y int
}

fun main() {
    v := Vertice{1, 2}
    ponteiro := &v

    p.X = 4 // mesmo que (*p).X

    fmt.Println(v)
}
```

Uma **Struct** pode ser criada apenas chamando por seu nome e passando seus campos. Ao usar a síntaxe **NomeCampo: valor** é possível determinar qual campos recebe qual valor sem depender da ordem e não passar um valor para um campo fara com que seja o valor zero do seu respectivo **Tipo**. O prefixo **&** retorna o ponteiro para o valor da estrutura.

```go
type Vertice struct {
    X, Y int
}

def main() {
    verticeA = Vertex{1, 2} // -> Vertice X=1, Y=2
    verticeB = Vertex{X: 1} // -> Vertice X=1, Y=0
    verticeC = Vertex{}     // -> Vertice X=0, Y=0
    ponteiroA = &verticeA   // -> **Tipo** *Vertice
}

```

### 11 - Arrays

A estrutura **Array** é o **Tipo** **[n]T** onde **n** é uma quantidade de valores e **T** é um **Tipo**. Importante notar que uma estrutura **Array** não pode ser redimensionado (ter sua quantidade de valores alterada).

```go
def main() {
    var array [2]string
    
    array[0] = "A"
    array[1] = "B"
}
```

### 12 - Slices

A estrutura **Slice** é uma estrutura que armazena uma quantidade **n** de valores, mas que ao crontrário de um **Array**, pode ser redimensionada dinamicamente. O **Tipo** **[]T** é uma **Slice** de elementos do **Tipo** **T**, incluindo outras **Slices**.

Uma **Slice** pode ser criadas a partir de um array recebendo dois índices (limite inferior e limite superior) separados por **:**, que a preenchem com valores incluindo o limite inferior até excluindo o limite superior ([limite inferior : limite superior[)

```go
func main() {
	array := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var slice []int = array[1:4]
}
```

**Slices** não armazenam nenhum dado por si só, mas na verdade apenas descrevem uma seção de um **Array**.

Mudar valores em um **Slice** vai refletir nos valores de todos os **Slices** que estiverem referenciando o mesmo **Array**

Um **Slice** literal é igual a um **Array** literal, só que sem o tamanho, e sua criação cria um **Array** e em seguida um **Slice** que referencia este **Array**

**Slices** podem ser criados com o limite inferior (padrão 0) e/ou limite superior omitidos (padrão tamanho do **Array** de referência)

```go
func main() {
	array := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	var sliceA []int = array[1:4]
    var sliceB []int = array[:4]
    var sliceC []int = array[1:]
    var sliceD []int = array[:]
}
```

Uma **Slice** tem duas propriedades importantes:
- comprimento:
    - É quantidade de elementos que ela contém;
    - É obtida através da expressão **Len**;
- capacidade:
     - É quantidade de elementos que o **Array** ao qual ela referencia possuí;
    - É obtida através da expressão **Cap()**;

O valor zero de uma **Slice** é **nil**, o **Método** será chamado com um **nil Receiver**. e, nesses casos, ela tem comprimento e capacidade 0 e não referência nenhum **Array**.

**Slices** podem ser criadas usando a função interna **Make** que aloca um **Array** de zeros e retorna a **Slice** já vínculada à este **Array**. Ela aceita como parâmetros, em ordem, o **Array**, o comprimento e a capacidade (opcional).

```go
func main() {
    a := make([]int, 5)
    b := make([]int, 0, 5)
}
```

É possível adicionar novos valores à uma **Slice** usando a função interna **Append** que adiciona valores ao fim da **Slice**. Caso a quantidade de valores inseridos ultrapasse a capacidade do **Slice** (dado o **Array** que ela referencia), a função **Append** aloca um novo **Array** que comporte esta quantidade, retornando uma **Slice** que aponte para o novo **Array** alocado.


```go
func main() {
    var slice []int

    slice = append(slice, 0)
    slice = aplend(slice, 1, 2, ..., 100)
}
```

### 13 - Range

O **Range** permite usar o **For** para iterar através de um **Slice** ou um **Map**, retornando, nesta ordem, o índice e uma cópia do elemento neste índice. Ambos os valores podem ser ignorados usando **_** e o valor também pode ser omitido.

```go
func main() {
    var slice = ...

    for indice, valor := range slice {
        ...
    }

    for _, valor := range slice {
        ...
    }

    for indice, _ := range slice {
        ...
    }

    for indice := range slice {
        ...
    }
}
```

### 14 - Maps

Um **Map** mapeia chaves para valores. O valor zero de um **Map** é **nil**, o **Método** será chamado com um **nil Receiver**. e não possuí chaves nem pode ter chaves adicionadas.

A função interna **Make** também pode retornar um **Map** de um determinado **Tipo** inicializado e pronto para o uso.

```go
func main() {
    mapa = make(map[string]string)

    mapa["a"] = "b"
}
```

Um **Map** literal é igual a uma **Struct** literal, mas suas chaves são obrigatórias. Já os valores, caso sejam um **Tipo** nomeado, o nome do **Tipo** pode ser omitido do valor quando este for atribuído à uma chave.

```go
type Vertice struct {
    X, Y float
}

func main() {
    var mapaA = map[string]Vertice{
        "casa": Vertice{1, 2}
        "trabalho": Vertice{2, 1}
    }

    var mapaB = map[string]Vertice{
        "casa": {1, 2}
        "trabalho": {2, 1}
    }
}
```

A função interna **Delete** pode ser usada para deletar um elemento de um **Map**. Ao buscar um elemento, é retornado um par de valores sendo o primeiro o elemento (ou o valor zero do **Tipo** do elemento) e o segundo um booleano que representa se o elemento existe ou não no **Map**

```go

func main() {
    var mapa = map[string]string{
        "a": "x"
        "b": "y"
    }

    elementoB, existe = mapa["b"] // -> y, true
    delete(mapa, "b")
    elementoB, existe = mapa["b"] // -> "", false
}
```

## 002 - Métodos e Interfaces

### 15 - Métodos 

GO não possuí classes, porém é possível criar **Métodos** para os **Tipos** (qualquer **Tipo**). **Métodos** são funções que recebem um argumento especial chamado **Receiver** que referência o **Tipo** ao qual este **Método** está vínculado.

O **Método** obrigatóriamente deve fazer parte do mesmo **Pacote** que o **Tipo** definido no **Receiver**.

O **Receiver** é colocado entre a palavra-chave **Func** e o nome do **Método**

```go

type Vertice struct {
    X, Y, int
}

func (v Vertice) Somar() int {
    return v.X + v.Y
}

func main() {
    v := Vertice{3, 4}
    fmt.Println(v.Somar())
}

```

**Receivers** também podem ser **Ponteiros**, o que implica que **Métodos** que recebem esses **Receivers** podem alterar diretamente o valor para o qual o **Receiver** aponta.

Dado que **Métodos** muito mais comumente precisam alterar os seus **Receivers**, é muito mais comum que os **Receivers** sejam **Ponteiros**.

Observação importante, **Funções** que recebem um argumento, devem receber um argumento do **Tipo** especifico dele, porém, **Métodos** que possuem um **Receiver** aceitam tanto um valor como um **Ponteiro** como **Receiver** quando chamados.

```go
//AbsFunc -> Função
//.Abs ->  Método

var v Vertex
fmt.Println(AbsFunc(v))  // OK
fmt.Println(AbsFunc(&v)) // Compile error!

var v Vertex
fmt.Println(v.Abs()) // OK
p := &v
fmt.Println(p.Abs()) // OK
```

Existem dois motivos para ecolher usar um **Ponteiro** como **Receiver** ao invés de usar um valor:

- Motivo 1: o **Método** pode modificar o valor para o qual o **Receiver Ponteiro** aponta;

- Motivo 2: evitar copiar o valor a cada chamada do **Método**;  

### 16 - Interfaces

O **Tipo Interface** é um conjunto de **Métodos**. Um valor do **Tipo Interface** pode armazenar qualquer valor que implemente estes **Métodos**.

Um **Tipo** implementa uma **Interface** ao implementar seus **Métodos**, fazendo isso de maneira implícita (não existe uma palavra-chave expecífica, como "implements").

```go
type InterfaceA interface {
    MetodoA()
}

type EstruturaA struct {
    StringA string
}

// Este método implementa a InterfaceA implicitamente
func (x EstruturaA) MetodoA() {
    ...
}

func main() {
    var y InterfaceA = EstruturaA{"teste"}
    y.MetodoA()
}
```

O valor de **Interface** pode ser entendido como uma tupla de valor e **Tipo concreto**. Chamar um **Método** em um valor do **Tipo Interface** executa o **Método** de mesmo nome localizado no **Tipo** que tem o **Método** que implementa a **Interface**.

```go

type InterfaceA interface {
    MetodoA()
}

type EstruturaA {
    String string
}

func (estrutura *EstruturaA) MetodoA() {
    ...
}

func (texto String) MetodoA() {
    ...
}

// Aqui temos que EstruturaA e String agora possuem o método MetodoA e, portanto, ambas agora estão "implementando" a Interface A;

// Quando o MetodoA for chamado em um valor do tipo EstruturaA, o método que ele vai executar é o MetodoA da EstrturaA e não o da String. O inverso também é válido;
```

Se o valor de **Tipo concreto** dentro da **Interface** for **nil** (pode acontecer, por exemplo, quanto usado **Tipos** com valor zero **nil** e este só foram iniciados sem atribuir nenhum valor), o **Método** será chamado com um **nil Receiver**.

```go
type I interface {
	M()
}

type T struct {
	S string
}

func (t *T) M() {
	if t == nil {
		fmt.Println("<nil>")
		return
	}
	fmt.Println(t.S)
}

func main() {
	var i I

	var t *T
	i = t           // -> Valor nil
	describe(i)
	i.M()

	i = &T{"hello"} // -> Valor atribuído
	describe(i)
	i.M()
}

func describe(i I) {
	fmt.Printf("(%v, %T)\n", i, i)
}
```

Já o valor zero de uma **Interface** (**nil**) não possui nem valor nem **Tipo concreto** e tentar chamar **Métodos** de um valor **Tipo Interface nil** causa um erro de tempo de execução já que a tupla da **Interface** não possuí um **Tipo** para indicar qual **Método** chamar.

Um **Tipo Interface** pode especificar "0" **Métodos**, sendo chamado de **Interface Vazia** nesse caso. Uma **Interface Vazia** pode receber valores de qualquer **Tipo** e são utilizadas para lidar com valores de **Tipo desconhecido**.

### 17 - Asserções de Tipo

A **Asserção de Tipo** permite obter a **Interface** de um valor respectivo. Ao fazer essa asserção, é testa se uma variável é do **Tipo** específico e atribuí o valor deste **Tipo** à variável. Ao fazer a **Asserção de Tipo**, se não for declarado o segundo valor a ser recebido e a asserção não for de **Tipo** equivalente, isso vai causar **Pânico**.

```go
// -> t, ok := i.(T)
...
var valorInterface interface{} = "hello"

valorString     := valorInterface.(string)  // -> hello
valorString, ok := valorInterface.(string)  // -> hello true
valorFloat,  ok := valorInterface.(float64) // -> 0     false
valorFloat      := valorInterface.(float64) // -> panic: interface conversion: interface {} is string, not float64
...
```

### 18 - Type Switch

O **Type Switch** é um construto que permite realizar diversas inferências em sequência. Ele fuciona como um **Switch** no geral, mudando apenas que em cada **case** está sendo comparado os **Tipos** e não valores.

```go
...
var valorInterface interface{} = "..."

switch valor := valorInterface.(type) {
case int:
    ...
case string:
    ...
default:
    ...
}
```

### 19 - Stringers

Uma das **Interfaces** mais ubíqua (*recorrente, onipresente e etc*) é a **Stringer** definida pelo pacote **fmt**. A **Stringer** é um **Tipo** que se define como uma **string** e o pacote **fmt**, como muitos outros, usam essa **Interface** para exibir valores.

```go
type Stringer interface {
    String() string
}
```

### 20 - Errors 

Programas Go expressam erros com valores **error**. O **Tipo erro** é uma **Interface** embutida similar ao **fmt.Stringer**.

```go
type error interface {
    Error() string
}
```

Para lidar com os retornos de erros (um valor **error**) é necessário testar se o erro é igual a **nil**.

```go
valor, erro := strconv.Atoi("42")

if err != nil {
    ...
}

...

// -> error nil é um sucesso
// -> error não nil é um fracasso
```

### 21 - Readers

O pacote **io** específica a **Interface io.Reader** que representa o fim da leitura de um fluxo de dados e muitas das bibliotecas padrões do Go contém diversas implementações desta **Interface** (como arquivos, conexões de internet, compressores, cifras e outros). 

Um dos **Métodos** da **Interface io.Reader** é o **Método Read** que popula uma **Slice** de bytes com dados e então retorna a quantidade de bytes populados e um valor de erro (incluindo um erro **io.EOF** quando o fluxo acaba).

```go
package main

import (
    "fmt",
    "io",
    "strings"
)

func main() {
    leitor := strings.NewReader("Olá, leitor!")

    sliceBytes := make([]byte, 8)

    for {
        valor, erro := leitor.Read(sliceBytes)
        
        fmt.Printf("valor = %v erro = %v sliceBytes = %v\n", valor, erro, sliceBytes)

		fmt.Printf("sliceBytes[:valor] = %q\n", sliceBytes[:valor])

        if erro == io.EOF {
            break
        }
    }
}
```

### 22 - Images

O pacote **image** define a **Interface Image**.

## 003 - Generics

### 23 - Parâmetros de Tipo

**Funções** Go podem ser escritas para funcionarem com parâmetros de múltiplos **Tipos**. O parâmetro de **Tipo** em uma **Função** aparece entre colchetes antes dos argumentos da mesma.

```go
func Indice[T comparable](slice []T, valor T) int
```

A palavra-chave **comparable** torna possível o uso dos **Operadores** == e != em valores de **Tipo** e assim comparar **Tipos**.

### 24 - Tipos Genéricos

Em adição à **Funções Genéricas**, Go também suporta **Tipos Genéricos**, sendo capaz de atribuir o parâmetro de **Tipo**.

```go
...
type Lista[T any] struct {
    next *List[T]
    val T
}
...
```

## 004 - Concorrência

### 25 - Goroutines

Uma **Goroutine** é uma **thread** leve e gerenciada pelo **Go runtime / tempo de execução do Go**.

```go

go f(x, y, z) // -> declaração
f(x, y, z) // -> inicialização
```

A avaliação dos elementos ("f", "x", "y" e "z") acontece na **Goroutine** atual. Já a execução de "f" acontece na nova **Goroutine**.

As **Goroutines** rodam no mesmo espaço de endereçamento o que faz com que o acesso a memória compartilhada esteja sincronizado.

### 26 - Channels

**Channels** são estruturas que premitem enviar e receber valores com o **Operador** de **Channels** *"<-"*.

```go
ch <- v // Envia v para o channel
v := <- ch // Recebe de ch e atribui o valor à v. 
```

Assim como **Maps** e **Slices**, **Channels** devem ser criados antes do uso.

```go
canal := make(chan int)
```

Por padrão, envios e recebimentos ficam bloqueados até a outra ponta estar disponível. Isto permite com que **Goroutines** se sincronizem sem travamentes ou variáveis condicionais explícitas.

```go
package main

import "fmt"

func somar(sliceInteiros []int, canal chan int) {
    soma := 0

    for _, valor := range sliceInteiros {
        soma += valor
    }

    canal <- soma 
}

func main() {
    sliceInteiros := []int{7, 2, 8, -9, 4, 0}

    canal := make(chan int)

    go sum(sliceInteiros[:len(sliceInteiros)/2], canal)
    go sum(sliceInteiros[len(sliceInteiros)/2:], canal)

    primeiraMetade, segundaMetade := <-c, <-c 

    soma = primeiraMetade + segundaMetade

    fmt.Println(primeiraMetade, segundaMetade, soma)
}
```

### 27 - Buffered Channels

**Channels** podem ser bufferizados, o que faz com que a capacidade de enviar para o **Channel** fique bloqueada enquanto o buffer estiver cheio e a capacidade de receber fique bloqueada enquanto o buffer estiver vazia. Para bufferizar um **Channel** basta passar o comprimento do buffer como segundo argumento na função **make**.

```go
canal := make(chan int, 100)
```

### 28 - Range e Close

O responsável por enviar pode fechar (**close**) um **Channel** para indicar que nenhum valor mais será enviado. Já quem recebe pode testar se um **Channel** foi fechado ao atribuit um segundo parametro para ser recebido: **after**.

```go
valor, aberto := <- canal // aqui, aberto seria o after
```

Caso **after** seja falso, então não há mais valores para serem recebidos e o **Channel** está fechado. 

```go
for indice := range canal // roda até o canal ser fechado
```

Duas observações importantes:

- Observação 1: Apenas que envia deve fechar o **Channel**, nunca quem recebe. Tentar enviar em um **Channel** fechado ira causar **Pânico**.

- Observação 2: **Channels** não são como arquivos que precisam sempre ser fechados. Fechar é apenas necessário quando especificamente quem está recebendo precisa saber que nenhum valor mais será retornado, como por exemplo do **range**.

### 29 - Select

A instrução **slect** faz com que uma **Goroutine** espere por múltiplas operações de comunicação, bloqueando até que um de seus **Cases** possa ser executado, então este é rodado. Caso múltiplos estejam aptos a serem executos, então a escolha de qual será executado é aleatória.

```go
...
select {
    case c <- x:
        x, y =  y, x+y
    case <- quit:
        fmt.Println("quit")
        return
}
...
```

O **Case** padrão (**default**) em um **select** é executado caso nenhum outro **Case** esteja apto. Use este para tentar enviar ou receber sem bloquear.

```go
...
select {
    case valor := <- canal:
        // fazer algo com valor
    default:
        // fazer outra coisa
}
...
```

### 30 - sync.Mutex

Caso não se queira usar de comunicação, trabalhar de maneira que apenas uma **Goroutine** possa acessar uma variável por vez evitando conflitos, nesse caso, será necessário realizar uma *exclusão mútua*. O nome convencional do tipo de estrutura responsável por isso é o **Mutex**.

A biblioteca padrão do Go que provê *exclusão mútua* é o **sync.Mutex** que possuí dois **Métodos**: **Lock** e **Unlock**.

Com estes **Métodos** é possível criar um bloco de código para ser executado com *exclusão mútua* ao envolvê-lo com **Lock** e **Unlock**. Também é possível utilizar o **defer** para garantir que o **Mutex** será destravado.

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type ContadorSeguroStruct struct {
    mutex sync.Mutex
    valores map[string]int
}

func (contador *ContadorSeguroStruct) Incrementar(chave string) {
    contador.mutex.Lock()
    contador.valor[chave]++
    contador.mutex.Unlock()
}

func (contador *ContadorSeguroStruct) Valor(chave string) int {
    contador.mutex.Lock()
    defer contador.mutex.Unlock()
    return contador.valor[chave]
}

func main() {
    contador := ContadorSeguro{valor: make(map[string]int)}

    for indice := 0; indice < 1000; indice ++ {
        go contador.Incrementar("alguma chave")
    }

    time.Sleep(time.Second)

    fmt.Println(contador.Valor("alguma chave"))
}
```

## 005 - Conteúdo Extra

- Aprofundamento na linguagem:
    - https://go.dev/doc/effective_go **(Effective Go)**

- Exercícios:
    - https://exercism.org/tracks/go **(Go Track no Exercism)**

- Exemplos para referência:
    - https://gobyexample.com/ **(Go By Example)**

- Referências, tutoriais, vídeos e mais: 
    - https://go.dev/doc/ **(Go Documentation)**

- Como organizar e trabalhar com código Go: 
    - https://go.dev/doc/code **(How to Write Go Code)**

- Biblioteca padrão:
    - https://go.dev/pkg/ **(Package reference)**

- Ajuda com a linguagem em si: 
    - https://go.dev/ref/spec **Language Spec**

- Concorrência:
    - https://www.youtube.com/watch?v=f6kdp27TYZs e https://go.dev/talks/2012/concurrency.slide **Go Concurrency Patterns**
    - https://www.youtube.com/watch?v=QDDwwePbDtw e https://go.dev/talks/2013/advconc.slide **Advanced Go Concurrency Patterns**
    - https://go.dev/doc/codewalk/sharemem/ **(Share Memory by Communicating)**

- Desenvolvimento WEB:
    - https://vimeo.com/53221558 e https://go.dev/talks/2012/simple.slide **(A simple programming environment)**
    - https://go.dev/doc/articles/wiki/ **(Writing Web Applications)**

- Tipo de funções Go:
    - https://go.dev/doc/codewalk/functions/ **(First Class Functions in GO)**

- Artigos:
    - https://go.dev/blog/ **Go Blog**