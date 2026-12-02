# Hash tables, load factor and amortized resizing

Objective: reason about expected and worst-case hash-table costs, compute load factors and distinguish expected time from amortized time. Hashing trades order for direct access and is the main example where the input distribution enters a complexity claim.

## Load factor

A hash table with \(m\) buckets holding \(n\) keys has load factor \(\alpha = n/m\). In separate chaining, an unsuccessful search examines the whole chain at the hashed bucket, which has expected length \(\alpha\) when the hash is uniform. A successful search examines about \(1+\alpha/2\) nodes. With open addressing and linear probing, the expected number of probes grows sharply as \(\alpha\) approaches one: an unsuccessful search needs about \(\tfrac12(1+1/(1-\alpha)^2)\) probes and a successful search about \(\tfrac12(1+1/(1-\alpha))\). The uniform-hashing approximation \(1/(1-\alpha)\) is a different model and understates linear probing at high load. The load factor must stay bounded away from one for these approximations to be useful.

## Collisions and chaining

A collision is two distinct keys hashing to the same bucket. Chaining stores a list per bucket, so collisions cost extra comparisons but never fill the table. Uniform hashing is an assumption about the hash function, not a theorem about arbitrary keys. A bad hash function can send every key to one bucket, which makes search \(\Theta(n)\) in the worst case. The expected bound is over the hash function or over a random input, and it says nothing about a particular adversarial key set.

## Resizing and amortized cost

When the load factor exceeds a threshold, allocate a larger table and reinsert every key. If the capacity doubles, the total number of reinsertions over \(n\) insertions from an empty table is \(n-1\) for \(n\) a power of two. The amortized cost per insertion is therefore constant, even though the single insertion that triggers a resize costs \(\Theta(n)\). This is an amortized claim about a sequence and does not require a distribution over keys. It is also separate from the expected claim about probe counts.

The learner should be able to compute a load factor, compare chaining with open addressing and say whether a stated bound is worst-case, expected or amortized.

## Definition

A hash table stores keys in \(m\) buckets by a hash function \(h\) that maps each key to an index. The load factor is \(\alpha = n/m\), the average number of keys per bucket. Collisions are resolved by chaining, which keeps a list per bucket, or by open addressing, which probes other slots.

## Worked example

Let \(m = 10\) and \(h(k) = k \bmod 10\), and insert 12, 22, 32, 45, 55, 67, 78. The bucket indices are 2, 2, 2, 5, 5, 7, 8. With chaining the bucket for 2 holds three keys, the bucket for 5 holds two, and the buckets for 7 and 8 hold one each. The load factor is \(7/10 = 0.7\). A successful search for 32 walks the chain at index 2, and an unsuccessful search for 43 walks the same chain and then stops, so its cost depends on the chain length rather than on \(n\) directly.

## Derivation

Under simple uniform hashing each key is equally likely to land in any bucket, independently of the others. The expected number of keys in a given bucket is therefore \(n/m = \alpha\). An unsuccessful search examines that whole chain, so its expected cost is \(\Theta(1 + \alpha)\): the constant covers the hash computation and the list head, and the \(\alpha\) covers the chain.

A successful search examines, on average, about half of its chain plus the key itself, giving \(\Theta(1 + \alpha/2)\). When \(\alpha\) is bounded by a constant the operations are constant time on average. A table that grows when \(\alpha\) exceeds a fixed threshold keeps that bound: doubling the capacity and rehashing \(n\) keys costs \(O(n)\), and spreading that cost over the insertions since the last resize gives \(O(1)\) amortized.

### Common mistake

The average-case bound is not a worst-case bound. If every key hashes to the same bucket, every operation walks a chain of length \(n\), and no amount of averaging over keys repairs an adversarial set. Universal hashing, which chooses the function at random from a family, is what makes the average argument apply to any fixed input.
