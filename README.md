This program is a CLI aggregator, so you can keep up with news or any kind of feed you want without leaving your terminal.

In order to run this program you will need:
- Postgres and Go installed.

Installation:
After downloading the files on your PC, go to the selected directory and run "go install" in order to install the program so you can start it with "gator" on you CLI.

How to use: to use the commands you always have the line starting with gator, then the command and the arguments

Commands:

register: register a new user so you can add feeds.
- gator register userx

reset: cleans the users and the feeds.
- gator reset
users: shows what users are registered.
- gator users

addfeed: adds a feed to later retrieve information from.
- gator addfeed "Tech Crunch" "https://techcrunch.com/feed"

feeds: show all registered feeds
- gator feeds

agg: aggregate the most recent changes to those feeds. (this command runs on a loop, so you need to specify the time of the pings and manually exit the loop with Ctrl + C)
- gator agg 1m

browse: Show all the news from the feeds the current user is following. You can limit how many you want to see, default is 2.
- gator browse 5
