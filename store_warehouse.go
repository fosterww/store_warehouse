package main

import (
	"encoding/json"
	"errors"
	"os"
)

type storeDTO struct {
	Seq   int       `json:"seq"`
	Items []Product `json:"items"`
}

func SaveToFile(s *Store, path string) error {
	items := make([]Product, 0, len(s.byID))
	for _, p := range s.byID {
		items = append(items, *p)
	}
	data := storeDTO{Seq: s.seq, Items: items}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func LoadFromFile(s *Store, path string) error {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer f.Close()

	var data storeDTO
	dec := json.NewDecoder(f)
	if err := dec.Decode(&data); err != nil {
		return err
	}
	s.byID = make(map[int]*Product, len(data.Items))
	for i := range data.Items {
		p := data.Items[i]
		s.byID[p.ID] = &p
	}
	s.seq = data.Seq
	return nil
}
