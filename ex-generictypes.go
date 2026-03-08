package main

import "fmt"

type Node[T any] struct {
	Val  T
	Next *Node[T]
}
type List[T any] struct {
	Head *Node[T]
	Tail *Node[T]
	Len  int
}

func (l *List[T]) append(v T) {
	//创建新节点
	newnode := &Node[T]{Val: v, Next: l.Head}
	//如果链表为空，新节点既是头节点又是尾节点
	if l.Head == nil {
		l.Head = newnode
		l.Tail = newnode
	} else {
		//将新节点连接到链表尾部
		l.Tail.Next = newnode
		//更新尾节点
		l.Tail = newnode
		//更新链表长度
	}
	l.Len++
}

// 2. Get：按索引查找节点值（索引从0开始），返回值+是否找到
func (l *List[T]) get(index int) (T, bool) {
	//如果索引无效，返回零值和false
	if index < 0 || index >= l.Len {
		return *new(T), false
	}
	//遍历链表，找到指定索引的节点
	//从头节点开始遍历
	cur := l.Head
	for i := 0; i < index; i++ {
		cur = cur.Next
	}
	//返回找到的节点值和true
	return cur.Val, true
}

// 3. Delete：按索引删除节点，返回是否删除成功
func (l *List[T]) delete(index int) bool {

	if index < 0 || index >= l.Len {
		return false
	}
	//如果要删除的是头节点，更新头节点
	if index == 0 {
		l.Head = l.Head.Next
		//如果链表只有一个节点，删除后头尾节点都为空
		if l.Head == nil {
			l.Tail = nil
		}
		l.Len--
		return true
	}
	cur := l.Head
	for i := 0; i < index; i++ {
		cur = cur.Next

	}
	//删除指定索引的节点
	cur.Next = cur.Next.Next
	//如果删除的是尾节点，更新尾节点
	if index == l.Len-1 {
		l.Tail = cur
	}
	l.Len--
	return true

}
func (l *List[T]) clear() {
	l.Head = nil
	l.Tail = nil
	l.Len = 0
}

func main() {
	intlist := &List[int]{}
	intlist.append(1)
	intlist.append(2)
	intlist.append(3)
	intlist.append(4)
	intlist.append(5)
	fmt.Println("int链表长度：", intlist.Len) // 输出：3
	// 按索引查找
	get, b := intlist.get(1)
	fmt.Println("get:", get, b)
	// 删除索引为1的节点
	intlist.delete(1)
	fmt.Println("int链表长度：", intlist.Len) // 输出：4
	type User struct {
		ID   int
		Name string
	}
	uselist := &List[User]{}
	uselist.append(User{ID: 1, Name: "张三"})
	uselist.append(User{ID: 2, Name: "李四"})
	uselist.append(User{ID: 3, Name: "王五"})
	fmt.Println("uselist链表长度：", uselist.Len) // 输出：3
	uselist.clear()
	fmt.Println("uselist链表长度：", uselist.Len) // 输出：0
}
