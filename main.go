package main

import (
	"fmt"
)

// Estrutura do Nó
type Node struct {
	name string
	next *Node
}

// Estrutura da Fila
type Queue struct {
	head *Node
	tail *Node
	size int
}

// Inserir pessoa na fila
func (q *Queue) Enqueue(name string) {
	newNode := &Node{name: name}

	if q.tail == nil {
		q.head = newNode
		q.tail = newNode
	} else {
		q.tail.next = newNode
		q.tail = newNode
	}

	q.size++
	fmt.Println("Pessoa adicionada:", name)
}

// Atender (remover do início)
func (q *Queue) Dequeue() {
	if q.head == nil {
		fmt.Println("Fila vazia!")
		return
	}

	removed := q.head
	q.head = q.head.next

	if q.head == nil {
		q.tail = nil
	}

	q.size--
	fmt.Println("Atendido:", removed.name)
}

// Exibir fila
func (q *Queue) Display() {
	if q.head == nil {
		fmt.Println("Fila vazia!")
		return
	}

	current := q.head
	fmt.Println("Fila atual:")

	for current != nil {
		fmt.Println("-", current.name)
		current = current.next
	}
}

// Buscar pessoa
func (q *Queue) Search(name string) {
	current := q.head
	position := 1

	for current != nil {
		if current.name == name {
			fmt.Printf("Pessoa '%s' encontrada na posição %d\n", name, position)
			return
		}
		current = current.next
		position++
	}

	fmt.Println("Pessoa não encontrada.")
}

// Contar elementos
func (q *Queue) Count() {
	fmt.Println("Total de pessoas na fila:", q.size)
}

// Menu
func main() {
	queue := Queue{}
	var option int
	var name string

	for {
		fmt.Println("\n=== Sistema de Fila === \n1 - Inserir pessoa\n2 - Atender pessoa\n3 - Exibir fila\n4 - Buscar pessoa\n5 - Contar pessoas\n0 - Sair")
		fmt.Println("Escolha: ")
		fmt.Scan(&option)

		switch option {
		case 1:
			fmt.Print("Nome: ")
			fmt.Scan(&name)
			queue.Enqueue(name)

		case 2:
			queue.Dequeue()

		case 3:
			queue.Display()

		case 4:
			fmt.Print("Nome para buscar: ")
			fmt.Scan(&name)
			queue.Search(name)

		case 5:
			queue.Count()

		case 0:
			fmt.Println("Encerrando...")
			return

		default:
			fmt.Println("Opção inválida!")
		}
	}
}
