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

Want to know what the other functions do? Just read the code, it's not that complicated.

It's a personal tool, if you find it useful, use it. If not, just don't.

## License

MIT
