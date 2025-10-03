package main

import (
	"fmt"
	"strings"
)

type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

type Store struct {
	seq  int
	byID map[int]*Product
}

func NewStore() *Store {
	return &Store{byID: make(map[int]*Product)}
}

func (s *Store) nextID() int {
	s.seq++
	return s.seq
}

func (s *Store) Add(name string, price float64, stock int) *Product {
	p := &Product{ID: s.nextID(), Name: name, Price: price, Stock: stock}
	s.byID[p.ID] = p
	return p
}

func (s *Store) List() []*Product {
	items := make([]*Product, 0, len(s.byID))
	for _, p := range s.byID {
		items = append(items, p)
	}
	return items
}

func (s *Store) Get(id int) (*Product, bool) {
	p, ok := s.byID[id]
	return p, ok
}

func (s *Store) Delete(id int) bool {
	if _, ok := s.byID[id]; ok {
		delete(s.byID, id)
		return true
	}
	return false
}

func (s *Store) Update(id int, name string, price float64, stock int) error {
	p, ok := s.byID[id]
	if !ok {
		return fmt.Errorf("product with ID %d not found", id)
	}
	p.Name = name
	p.Price = price
	p.Stock = stock
	return nil
}

func (s *Store) Buy(id int, qty int) error {
	p, ok := s.byID[id]
	if !ok {
		return fmt.Errorf("product with ID %d not found", id)
	}
	if qty <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	if p.Stock < qty {
		return fmt.Errorf("insufficient stock for product ID %d", id)
	}
	p.Stock -= qty
	return nil
}

func (s *Store) Search(sub string) []*Product {
	sub = strings.ToLower(strings.TrimSpace(sub))
	if sub == "" {
		return nil
	}
	var res []*Product
	for _, p := range s.byID {
		if strings.Contains(strings.ToLower(p.Name), sub) {
			res = append(res, p)
		}
	}
	return res
}
