---
title: Hash table with chaining
section: Algorithms
order: 160
---
Adds and removes keys that share a bucket, by following the links of the bucket's list.

```kgf
algorithm "Hash table with chaining"

h: hash[5] = [1: {6, 11}, 3: {8}]
cur: pointer at _

step "Add 16: 16 mod 5 = 1, so look in bucket 1" { highlight h[1]; point cur at h{6} }

step "6 is not 16: follow the link" { highlight h{6}; point cur at h{11} }

step "11 is not 16: follow the link" { highlight h{11}; point cur at _ }

step "16 is not there yet, so put it at the front" {
  new h{16}
  set h{16}.next = h{6}
  set h[1] = h{16}
}

step "Add 4: 4 mod 5 = 4, so look in bucket 4" { highlight h[4] }

step "4 is not there yet, so put it at the front" { new h{4}; set h[4] = h{4} }

step "Remove 6: 6 mod 5 = 1, so look in bucket 1" { highlight h[1]; point cur at h{16} }

step "16 is not 6: follow the link" { highlight h{16}; point cur at h{6} }

step "Found 6: link past it" { highlight h{6}; set h{16}.next = h{11} }

step "Nothing in the table leads to 6, so remove it" { point cur at _; remove h{6} }
```
