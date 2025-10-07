# socks5-multiplexer
A SOCKS5 proxy that routes your connection to other SOCKS5 proxies using a simple routing table.

At work, I had a lot of SSH jumps (and therefore, SOCKS5 proxies - using `ssh -D`).
L3-routing through each of them was painful, because [`tun2socks`](https://github.com/xjasonlyu/tun2socks)
didn't really offer a way to combine SOCKS proxies. So this project was born to fill that gap.

# How to use
- Ensure you have Go 1.25 on your machine. Clone this repo.
- Make your own `config.yaml` - the program expects it in the working directory. See the [example](./config-example.yaml).
- `go run main.go`, or build an executable with `go build` and run.
- Upon startup the proxy listens on port 45080 on **all interfaces** (open an issue if this is a problem for you).
Point your favourite SOCKS5-aware program to this port.
- Enjoy.

# License
[MIT License](./LICENSE).