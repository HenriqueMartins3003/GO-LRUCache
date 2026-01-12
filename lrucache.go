package lru3

type Item struct {
	key   string
	value any
	next  *Item
	prev  *Item
}

type LRUCache struct {
	capacity int
	dict     map[string]*Item
	items    *Item
	head     *Item
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		dict:     make(map[string]*Item),
	}
}

func (l *LRUCache) Set(key string, value any) {
	if len(l.dict) == l.capacity {
		leastitem := l.items

		delete(l.dict, leastitem.key)
		l.items.key = key
		l.items.value = value
		l.dict[key] = l.items
		return
	}

	newItem := &Item{key: key, value: value}
	newItem.next = l.items
	l.items = newItem
	l.dict[key] = newItem

	if l.items.next == nil {
		l.head = l.items
	}
}

func (l *LRUCache) Get(key string) any {
	item, ok := l.dict[key]

	if !ok {
		return -1
	}
	if item == l.head {
		return item.value
	}

	if item.prev != nil {
		item.prev.next = item.next
	}

	if item == l.items {
		l.items = item.next
	}

	l.head.next = item
	item.prev = l.head
	item.next = nil
	l.head = item

	return item.value
}
