# IM WORKING HERE

A simple online room for those who wants to feel connected.
There is no interaction, just people online doing their things.

## How to run
* Install dependencies
```bash
go mod download
```

* Run or build and run
```bash
# to run
go run cmd/main.go

# or

# to build and run
go build cmd/main.go
./main
```

### Docker image
There is a Docker image if you want to use it.

```bash
docker build --tag bday .

docker run -p 8080:8080 bday
```

## Roadmap
Things we need to do:
* [ ] Create a live radio streaming to the room
