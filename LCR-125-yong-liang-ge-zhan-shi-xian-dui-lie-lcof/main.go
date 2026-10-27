package main

import "fmt"

type CQueue struct {
	queue []int
}

func Constructor() CQueue {
	return CQueue{queue: []int{}}
}

func (this *CQueue) AppendTail(value int) {
	this.queue = append(this.queue, value)
}

func (this *CQueue) DeleteHead() int {
	if len(this.queue) == 0 {
		return -1
	} else {
		head := this.queue[0]
		this.queue = this.queue[1:]
		return head
	}
}

/**
 * Your CQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.AppendTail(value);
 * param_2 := obj.DeleteHead();
 */

func main() {
	obj := Constructor()
	obj.AppendTail(1)
	obj.AppendTail(2)
	param_2 := obj.DeleteHead()
	fmt.Println(param_2)
}
