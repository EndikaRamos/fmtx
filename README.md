# fmtx

Small formatting helpers for my Go projects. Zero external dependencies.

I just prefer reading `fmtx.Eprintln(err)` instead of writing `fmt.Fprintln(os.Stderr, err)` everywhere.

And sometimes I just want to use `Printf` with a newline without having to write `\n` every single time.

Yes, I know I can do all of this with the standard library, that's exactly what I'm using inside the functions xD.

I'll add more functions when I need them, change names if I don't like them and probably remove some of them too.

I usually say, make the repetitive easy to read, so what matters has room to stand out.

## Install

```bash
go get github.com/EndikaRamos/fmtx
```

## Usage

```go
import "github.com/EndikaRamos/fmtx"

fmtx.Eprint("Something went wrong")
fmtx.Eprintln("Error:", err)
fmtx.Eprintf("Cannot open %s\n", filename)

fmtx.Printfln("Listening on port %d", port)
fmtx.Fprintfln(writer, "Found %d results", count)

fmtx.WrapError("Cannot load configuration", err)
```

## Tables and CSV

Define each column by its key and value, with an optional display title.

```go
type User struct {
	Name string
	Role string
}

users := []User{{Name: "admin", Role: "Administrator"}}
columns := []fmtx.Column[User]{
	{Key: "name", Value: func(user User) any { return user.Name }},
	{Key: "role", Title: "Role name", Value: func(user User) any { return user.Role }},
}

fmtx.WriteText(os.Stdout, columns, users)
fmtx.WriteCSV(os.Stdout, ',', columns, users)
```

Text tables use display titles and replace control characters in cells. CSV uses the stable keys as headers; use `WriteCSVWithTitles` for display titles. CSV writes the original values, so apply any spreadsheet formula protection required by your application before exporting.

`ReadCSV` reads columns by key in any order, rejecting missing, duplicate or unknown keys. `ReadCSVWithSeparator` accepts a custom separator. A CSV with only its header returns an empty list.

Want to know what the other functions do? Just read the code, it's not that complicated.

It's a personal tool, if you find it useful, use it. If not, just don't.

## License

MIT
