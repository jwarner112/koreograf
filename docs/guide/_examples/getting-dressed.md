---
title: Topological sort
section: Algorithms
order: 200
---
Works out an order to get dressed in, where the shoes must wait for the socks and the trousers.

```kgf
# What to put on first, by Kahn's topological sort. Each node shows how many things must still go on before it.
algorithm "Getting dressed"

g "Clothes": graph = {
        socks "Socks": 0,
  trousers "Trousers": 0,
        shoes "Shoes": 2,
          belt "Belt": 1,
         socks->shoes,
      trousers->shoes,
       trousers->belt,
}
layout g map {
  socks    shoes
  trousers belt
}

ready "Can go on now": queue = []
order "In order": queue = []

step "Nothing has to go on before the socks or the trousers" {
  push ready "Socks"
  push ready "Trousers"
}

step "Put on the socks" { pop ready; push order "Socks"; mark g{socks} }

step "The shoes now wait for 1 more" { highlight g{from socks to shoes}; set g{shoes} = 1 }

step "Put on the trousers" { pop ready; push order "Trousers"; mark g{trousers} }

step "The shoes wait for nothing more" {
  highlight g{from trousers to shoes}
  set g{shoes} = 0
  push ready "Shoes"
}

step "The belt waits for nothing more" {
  highlight g{from trousers to belt}
  set g{belt} = 0
  push ready "Belt"
}

step "Put on the shoes" { pop ready; push order "Shoes"; mark g{shoes} }

step "Put on the belt" { pop ready; push order "Belt"; mark g{belt} }
```
