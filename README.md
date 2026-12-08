# easy-registry-httpcache

**A library, not a plugin.** It implements the plain-HTTP package-tree mirror
that several ecosystems share (CRAN, Hackage, CPAN, LuaRocks, Julia, opam,
Stackage, Bazel BCR, the Jenkins update center, AUR). Depends only on
`github.com/easydev-org/easy-registry/core`.

It does **not** register any protocol on import. The trees are one behaviour
parameterised by name, and each one lives in its own tiny plugin repo so it is
versioned, tested and maintained on its own:

| tree | plugin repo |
|---|---|
| hackage | [easy-registry-hackage](https://github.com/easydev-org/easy-registry-hackage) |
| cran | [easy-registry-cran](https://github.com/easydev-org/easy-registry-cran) |
| cpan | [easy-registry-cpan](https://github.com/easydev-org/easy-registry-cpan) |
| luarocks | [easy-registry-luarocks](https://github.com/easydev-org/easy-registry-luarocks) |
| juliapkg | [easy-registry-juliapkg](https://github.com/easydev-org/easy-registry-juliapkg) |
| opam | [easy-registry-opam](https://github.com/easydev-org/easy-registry-opam) |
| stackage | [easy-registry-stackage](https://github.com/easydev-org/easy-registry-stackage) |
| bazel | [easy-registry-bazel](https://github.com/easydev-org/easy-registry-bazel) |
| jenkins | [easy-registry-jenkins](https://github.com/easydev-org/easy-registry-jenkins) |
| aur | [easy-registry-aur](https://github.com/easydev-org/easy-registry-aur) |

Each of those repos is one line plus a `cmd/registry`:

```go
import hcache "github.com/easydev-org/easy-registry-httpcache"

func init() { hcache.Register("cran") }
```

## Use it directly

Register one tree yourself:

```go
import hcache "github.com/easydev-org/easy-registry-httpcache"

func init() { hcache.Register("cran") }  // exactly one protocol
```

`hcache.Trees` lists the supported tree names; `hcache.NewHandler(tree)` returns
the handler if you want to wire it manually. `cmd/registry` in this repo is a
dev/all-trees binary (mounts every tree) — it exists for local testing, not as
the shipped per-protocol server.

## Why not one package for all ten?

Because "import me and get ten protocols" hides what a build actually serves,
and a single-protocol binary that mounts the *module name* dies with
`unknown protocol`. One protocol per repo keeps the plugin boundary honest.
