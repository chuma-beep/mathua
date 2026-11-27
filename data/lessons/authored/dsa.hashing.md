# Hash tables, load factor and amortized resizing

Objective: reason about expected and worst-case hash-table costs, compute load factors and distinguish expected time from amortized time. Hashing trades order for direct access and is the main example where the input distribution enters a complexity claim.

## Load factor

A hash table with \(m\) buckets holding \(n\) keys has load factor \(\alpha = n/m\). In separate chaining, an unsuccessful search examines the whole chain at the hashed bucket, which has expected length \(\alpha\) when the hash is uniform. A successful search examines about \(1+\alpha/2\) nodes. With open addressing and linear probing, the expected number of probes grows sharply as \(\alpha\) approaches one: an unsuccessful search needs about \(\tfrac12(1+1/(1-\alpha)^2)\) probes and a successful search about \(\tfrac12(1+1/(1-\alpha))\). The uniform-hashing approximation \(1/(1-\alpha)\) is a different model and understates linear probing at high load. The load factor must stay bounded away from one for these approximations to be useful.

## Collisions and chaining

A collision is two distinct keys hashing to the same bucket. Chaining stores a list per bucket, so collisions cost extra comparisons but never fill the table. Uniform hashing is an assumption about the hash function, not a theorem about arbitrary keys. A bad hash function can send every key to one bucket, which makes search \(\Theta(n)\) in the worst case. The expected bound is over the hash function or over a random input, and it says nothing about a particular adversarial key set.

## Resizing and amortized cost

When the load factor exceeds a threshold, allocate a larger table and reinsert every key. If the capacity doubles, the total number of reinsertions over \(n\) insertions from an empty table is \(n-1\) for \(n\) a power of two. The amortized cost per insertion is therefore constant, even though the single insertion that triggers a resize costs \(\Theta(n)\). This is an amortized claim about a sequence and does not require a distribution over keys. It is also separate from the expected claim about probe counts.

The learner should be able to compute a load factor, compare chaining with open addressing and say whether a stated bound is worst-case, expected or amortized.
