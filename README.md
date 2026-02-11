# Welcome to the Blog AggreGATOR
---
## Prerequesite
It is a CLI program built in Go and using Postgres for database. Therefore, you will need to install Go and Postgres to run the program
- Install Go (Linux/WSL version):
```
sudo apt update
sudo apt install golang-go
```
Check to if it is install successfully:
`go version`

- Install Postgres (Linux/WSL):
`sudo apt install postgresql postgresql-contrib`
Check the install:
`psql --version`
---
## Install BlogaggreGATOR tool
Using `go install`
```
go install github.com/swissymissy/blogaggregator
```
---
# How to Use:
### Register:
Register a new user:
Command: `register <username>`
```
./blogaggregator register <username>

Exmaple:
./bloaggregator register Nghi

result:
user Nghi created: {ID:2b6b11e9-f904-4bef-932e-1af57a4c4b46 CreatedAt:2026-02-11 17:50:52.924588 +0000 +0000 UpdatedAt:2026-02-11 17:50:52.924588 +0000 +0000 Name:Nghi}
```
### Login
Command: `login <username>`
```
./bloggagregator login Nghi
```

### Users
List of registered users and current logging in user
Command: `users`
```
./blogaggregator users
```

### Add Feed
Add new Feed and start to follow feed
Command: `addfeed <feed-name> <feed-URL>`
```
./blogaggregator addfeed "Hacker News" https://news.ycombinator.com/rss
```

### Feeds
List out all current feeds in database
Command: `feeds`
```
./blogaggregator feeds
```

### Follow
Start following a specific feed in the database
Command: `follow <URL>`
```
./blogaggregator follow https://news.ycombinator.com/rss
R has followed Hacker News successfully!
```

### Following
List out all feeds that current user is following
Command: `following`
```
./blogaggregator following
```
Result:
```
Following Feeds:
Hacker News
```

### Unfollow
Unfollow a feed 
Command: `unfollow <URL>`
```
./bloaggregator unfollow https://news.ycombinator.com/rss`
```
Result:
```
Unfollow feed Hacker News successfully!
```

### Agg
This command will constantly scraping posts from feeds that the user is following and store in the datatbase after every certain duration: 10s, 20s, 10m. etc.
Command: `agg <duration>`
```
./blogaggregator agg 10s
```

### Browse
This command will print the posts that are stored in database to the terminal. Default limit is 2 posts, but can also be any amount of posts
Command: `browse` or `browse <limit-posts>`
```
./blogaggregator browse

./blogaggregator browse 5
```

### Reset
Reset the database. 
Command: `reset`
```
./blogaggregator reset
```
---



