package main

import(
	_ "github.com/lib/pq"
	"fmt"
	"os"
	"gator/internal/config"
	"database/sql"
	"gator/internal/database"
	"log"

)

func handlerInitialize (state) commands{

	cmds := commands{
		handlers: make(map[string]func(*state, command) error) ,
	}

	cmds.register("login", handlerLogin)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("register", handlerRegister)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", handlerAddFeed)
	cmds.register("feeds", handlerGetFeeds)
	cmds.register("follow", handlerFollow)
	cmds.register("following", handlerFollowing)

	return cmds
}
func main() {
	cfg, err := config.Read()
	if err != nil{
		fmt.Println(err)
		os.Exit(1)
		return 
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		log.Fatalf("error connecting to db: %v", err)
	}
	defer db.Close()
	dbQueries := database.New(db)

	state := state{
		db:  dbQueries,
		cfg: &cfg,
	}

	commands:= handlerInitialize(state)

	args := os.Args

	if len(args) < 2 {
		fmt.Println("No command given")
		os.Exit(1)
		return 
	}

	command := command{args[1], args[2:]}

	err = commands.run(&state, command)

	if err != nil{
		fmt.Println(err)
		os.Exit(1)
	}



	os.Exit(0)
	return 
}
