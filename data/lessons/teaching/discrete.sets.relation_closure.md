# Closures of Relations

## Reflexive and Symmetric Closure

A relation on a set may lack a property that we need. The reflexive closure adds exactly the missing pairs of the form (a, a), and no others.

The symmetric closure adds the reverse of every pair that is present. If a pair and its reverse are both already present, nothing is added for that pair.

Closures are the smallest relations containing the original and satisfying the required property, which is why no unnecessary pairs are included.

## Transitive Closure

The transitive closure adds a pair (a, c) whenever there is a path from a to c through the original relation. It is the reachability relation of the corresponding directed graph.

Computing it by repeated composition works for small relations. Warshall's algorithm is the standard systematic method, and it updates a matrix of reachable pairs one intermediate vertex at a time.

The transitive closure is reflexive only if every vertex reaches itself, so reflexive and transitive closures are different operations.

## Counting the Additions

Questions about closures usually ask how many pairs must be added, or whether a particular pair belongs. Counting is easiest by comparing the original set with the closure set.

For a reflexive closure on a set of n elements, the answer is n minus the number of diagonal pairs already present. For a symmetric closure, count the pairs whose reverse is missing.

Transitive closures can add many pairs at once, so list the paths rather than guessing.

## Theorem (transitive closure is reachability)

The transitive closure of a relation $R$ on a finite set is
$$R^{+} = \bigcup_{k\ge 1} R^{k},$$
and it equals the set of pairs $(x,y)$ for which a directed path of positive length runs from $x$ to $y$ in the digraph of $R$.

## Proof

A pair lies in $R^k$ exactly when there are elements $x = x_0, x_1, \dots, x_k = y$ with each $(x_{i-1},x_i)\in R$, which is precisely a path of length $k$. Hence the union is the reachability relation. It contains $R$ and is transitive, since paths of lengths $j$ and $k$ concatenate into a path of length $j+k$. Any transitive relation $S$ containing $R$ contains every $R^k$ by induction on $k$, hence contains the union, so the union is the smallest transitive relation containing $R$.

## Worked example

Let $R = \{(1,2),(2,3)\}$ on $\{1,2,3\}$.

**Step 1.** $R^1 = \{(1,2),(2,3)\}$.

**Step 2.** Compose: $R^2 = \{(x,z) : \exists y,\ (x,y),(y,z)\in R\} = \{(1,3)\}$.

**Step 3.** $R^3 = \varnothing$ because there is no outgoing edge from $3$.

**Answer.** The closure is $\{(1,2),(2,3),(1,3)\}$.

**Check.** Applying the closure twice adds nothing new: composing $(1,3)$ with the original pairs yields no fresh pair, so it is idempotent.

### Common mistake

Computing only $R\cup R^2$ and stopping, which fails on longer chains. With $R = \{(1,2),(2,3),(3,4)\}$, one composition gives $(1,3)$ and $(2,4)$ but misses $(1,4)$, which appears only in $R^3$.
