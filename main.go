package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/mhetem/gator/internal/config"
	"github.com/mhetem/gator/internal/database"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)

	state := State{
		db:     dbQueries,
		CfgPtr: &cfg,
	}
	cmds := Commands{
		CommandNames: map[string]func(*State, Command) error{},
	}
	cmds.register("login", handlerLogin)
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	cmds.register("register", handlerRegister)

	cmds.register("reset", handlerReset)

	cmds.register("users", handlerUsers)

	cmds.register("agg", handlerAgg)

	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))

	cmds.register("feeds", handlerFeeds)

	cmds.register("follow", middlewareLoggedIn(handlerFollow))

	cmds.register("following", middlewareLoggedIn(handlerFollowing))

	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))

	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]
	cmd := Command{
		Name:     cmdName,
		Argument: cmdArgs,
	}

	err = cmds.run(&state, cmd)
	if err != nil {
		log.Fatal(err)
	}

}
