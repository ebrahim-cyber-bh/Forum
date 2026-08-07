# GameHub

A web forum for gamers, built with Go and SQLite.

The idea is simple: instead of one big messy feed, everything is split by the kind of game you're talking about. Minecraft talk goes in Minecraft, Dark Souls rage goes in Souls, and so on. Each category has its own look — its own colors, background and even its own like buttons — so you always know where you are.

You sign up, write a post, tag it with one or more categories, and people can comment on it and like or dislike it. That's the whole concept.

![All posts](screenshots/Forum_AllPosts.png)

## The categories

- **General** — anything gaming
- **Online Games** — competitive, esports, multiplayer
- **Story Games** — narrative and single-player
- **Souls Games** — the hard ones
- **Minecraft** — blocks

## What you can do

**Without an account** you can read everything — all posts, all categories, all comments.

**With an account** you can:

- Write posts (title + text, tagged with at least one category)
- Comment on any post
- Like or dislike posts *and* comments — click again to undo, or click the other one to switch
- Filter the feed by picking the categories you care about
- See your own posts and the posts you liked on your profile

Comments are sorted by likes, so the good ones end up on top.

## Screenshots

Login page:

![Login](screenshots/Forum_Login.png)

Every category has its own theme:

![Minecraft](screenshots/Forum_minecraft.png)

![Souls Games](screenshots/Forum_Soul.png)

![Story Games](screenshots/Forum_Story.png)

![Online Games](screenshots/Forum_online_games.png)

## Running it

You need **Go** and **GCC** (the SQLite driver needs a C compiler).

```bash
git clone https://github.com/<your-username>/Forum.git
cd Forum
go mod tidy
go run .
```

Then open **http://localhost:8090**.

The database builds itself on first run — it creates `forum.db`, makes the tables and adds the five categories. Nothing to set up.

Want a different port:

```bash
PORT=3000 go run .
```

Want to start over — delete the database and run again:

```bash
rm forum.db
go run .
```

## How it's built

No frameworks. Just Go's standard library, hand-written SQL and plain HTML/CSS.

```
main.go       the entry point, sets up the routes
Backend/
  DB/         database setup and all the queries
  login/      login, logout, sessions
  Register/   sign up and input validation
  home/       feed, category pages, filtering
  posts/      creating posts, comments, likes
  profile/    user profiles
  errors/     custom 400/404/405/500 pages
Frontend/     the HTML templates
static/       one CSS file per page
backgrounds/  the background images
```

Seven tables: users, sessions, posts, categories, post_categories, comments and likes.

A few notes on the account side:

- Passwords are hashed with bcrypt, never stored as text
- Sessions live in the database; the cookie only holds a random token, and it's HttpOnly
- Sessions last 24 hours, and logging in again ends your old one
- Usernames are 3–20 characters, passwords need 8+ with an uppercase, a lowercase, a number and a symbol
- You can log in with either your username or your email

## What's coming

Right now every like and comment reloads the page. The next step is adding **WebSockets** so it all happens live:

- Comments showing up the moment someone posts them
- Like counts updating instantly for everyone reading
- Private messages between users, with real-time chat
- A list of who's online right now
- Notifications when someone replies to your post
- Loading older posts as you scroll instead of all at once

After that: image uploads, editing and deleting your own posts, and a search bar.
