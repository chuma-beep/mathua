# The expander mixing lemma

The expander mixing lemma says a small second eigenvalue forces every pair of vertex sets to meet in nearly the expected number of edges.

## The estimate

For a \(d\)-regular graph with second adjacency eigenvalue \(\lambda\), every two sets \(S,T\) satisfy \(\left|e(S,T)-\frac{d|S||T|}{n}\right|\le\lambda\sqrt{|S||T|}\). The first term is the edge count a random \(d\)-regular graph would give.

## Consequences

When \(\lambda\) is much smaller than \(d\), the graph behaves like a random graph for edge counts. Every set of reasonable size has many neighbours, so the graph expands.

## The parameters

The expected number of edges between \(S\) and \(T\) is \(d|S||T|/n\). The deviation is controlled by \(\lambda\), which is at most \(d\) and is zero only for a union of complete graphs.

To check your understanding, compute the expected edges, take large sets and divide by the order.

A spectral gap turns into a uniform statement about how evenly edges spread between sets.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the expander mixing lemma)

For a $d$-regular graph on $n$ vertices with second eigenvalue $\lambda=\max(|\lambda_2|,|\lambda_n|)$, every pair of vertex sets $S,T$ satisfies
$$\Bigl|e(S,T)-\frac{d|S||T|}{n}\Bigr|\le\lambda\sqrt{|S||T|}.$$

## Proof

Let $x,y$ be the indicator vectors of $S,T$. Decompose them in the orthonormal eigenbasis: $x=\frac{|S|}{n}\mathbf 1+u$ with $u\perp\mathbf 1$, and similarly $y$. Then $x^{\mathsf T}Ay=\frac{d|S||T|}{n}+u^{\mathsf T}Au$, and $|u^{\mathsf T}Au|\le\lambda\|u\|\|v\|\le\lambda\sqrt{|S||T|}$ because $\|u\|^2=|S|(1-|S|/n)\le|S|$ and likewise for $y$.

## Worked example

**Step 1.** Take $G=K_{10}$, which is 9-regular with spectrum $9$ once and $-1$ nine times, so $\lambda=1$.
**Step 2.** The main term is $9|S||T|/10$, and the bound allows a deviation of at most $\sqrt{|S||T|}$.
**Step 3.** For disjoint $S,T$ of size 5 every one of the 25 cross pairs is an edge, so $e(S,T)=25$ against the main term $22.5$: the deviation $2.5$ sits below $\sqrt{25}=5$.

**Answer.** $\lambda=1$ makes the bound non-trivial, and the worst case is a set pair with deviation exactly $\sqrt{|S||T|}$.

**Check.** For $S=T$ of size 5 the ordered count is $2\cdot10=20$ against $22.5$, a deviation of $2.5$ again below $5$, so the lemma holds for both choices.

### Common mistake

using $\lambda_2$ instead of the larger of $|\lambda_2|$ and $|\lambda_n|$; a bipartite graph has a large negative eigenvalue and the bound fails without it.
