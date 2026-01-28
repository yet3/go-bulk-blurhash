# go-bulk-blurhash


Simple
```bash
go-bulk-blurhash ./images ./results
```

With options
```bash
go-bulk-blurhash ./images ./results -w=1920 -h=1080 -workers=20 -x=9 -y=6
```

Options
```
-workers   amount of workers (default: 10)

-w         blurhash image width (default: 480)
-h         blurhash image height (default: respects aspect ratio)

-x         blurhash x components (default: 4, range: 1-9)
-y         blurhash y components (default: 4, range: 1-9)
```
