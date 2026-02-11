package main

import (
	"os"
	"fmt"
	"database/sql"

	"github.com/swissymissy/blogaggregator/internal/config"
	"github.com/swissymissy/blogaggregator/internal/database"
	_ "github.com/lib/pq"
)

// state struct
type state struct {
	cfg *config.Config
	db *database.Queries
}

func main() {
	
	// read config file
	cfg, err := config.Read()
	if err != nil {
		fmt.Println("error reading config file: ", err)
		return 
	}

	// open gate to database
	db, err := sql.Open("postgres", cfg.DBURL )
	if err != nil {
		fmt.Println("error opening database")
		return 
	}
	defer db.Close() // it's good practice to close the DB

	dbQueries := database.New(db)

	// store config in new state
	newState := state {
		cfg: &cfg,
		db: dbQueries,
	}
	
	// initialize list of commands
	newCommands := commands{
		Cmnd: make(map[string]func(*state, command) error), // initialize map
	}
	newCommands.register("login", handlerLogin)
	newCommands.register("register", handlerRegister)
	newCommands.register("reset", handlerReset)
	newCommands.register("users", handlerUsers)
	newCommands.register("agg", handlerAgg)
	newCommands.register("addfeed", middlewareLoggedIn(handleraddFeed))
	newCommands.register("feeds", handlerFeeds)
	newCommands.register("follow", middlewareLoggedIn(handlerFollow))
	newCommands.register("following", middlewareLoggedIn(handlerFollowing))
	newCommands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	newCommands.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Println("missing argument")
		os.Exit(1)
	}

	newCmd := command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	// executing the command
	err = newCommands.run(&newState, newCmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	return
}