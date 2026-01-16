package main

import (
	"encoding/gob"
	"log"
	"os"
	"sync"
)

type Store struct {
	sync.Mutex
	File  string
	Users map[int64]*UserState
}

func LoadStore(file string) *Store {
	s := &Store{
		File:  file,
		Users: make(map[int64]*UserState),
	}

	f, err := os.Open(file)
	if err != nil {
		// файл ещё не создан
		return s
	}
	defer f.Close()

	if err := gob.NewDecoder(f).Decode(&s.Users); err != nil {
		log.Println("Failed to decode store:", err)
	}

	return s
}

func (s *Store) Save() {
	s.Lock()
	defer s.Unlock()

	f, err := os.Create(s.File)
	if err != nil {
		log.Println("Failed to save store:", err)
		return
	}
	defer f.Close()

	if err := gob.NewEncoder(f).Encode(s.Users); err != nil {
		log.Println("Failed to encode store:", err)
	}
}

func (s *Store) Get(chatID int64) *UserState {
	s.Lock()
	defer s.Unlock()

	if user, ok := s.Users[chatID]; ok {
		return user
	}
	user := NewUserState()
	s.Users[chatID] = user
	return user
}

func (s *Store) Delete(chatID int64) {
	s.Lock()
	defer s.Unlock()
	delete(s.Users, chatID)
}
