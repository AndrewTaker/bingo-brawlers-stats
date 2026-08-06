package main

import (
	"bb/internal/service"
	"bb/internal/store"
	"context"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"
)

func main() {
	username := flag.String("u", "", "username")
	password := flag.String("p", "", "password")
	superuser := flag.Bool("s", false, "create the user as a superuser")
	dbPath := flag.String("db", "./bb.sqlite3", "path to the sqlite database")
	flag.Parse()

	if strings.TrimSpace(*username) == "" {
		log.Fatal("usage: seed -u <username> -p <password> [-s]")
	}

	st, err := store.NewStore(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc := service.NewService(st)

	user, err := svc.UpsertUser(ctx, service.CreateUserParams{
		Username:    *username,
		Password:    *password,
		IsSuperuser: *superuser,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("seeded user %q (id=%d, superuser=%v)\n", user.Username, user.ID, user.IsSuperuser)
}
