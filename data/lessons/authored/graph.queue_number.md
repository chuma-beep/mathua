# The queue number

A queue layout places vertices on a line and puts edges in queues so that no two edges of a queue nest.

## The definition

Vertices lie on a line and each edge is assigned to a queue. Two edges in the same queue may not nest, meaning their endpoints cannot alternate along the line. The queue number is the least number of queues.

## Nesting versus crossing

A book embedding forbids crossings within a page, while a queue layout forbids nesting within a queue. The two parameters are dual, and a graph can have small page number and large queue number or the reverse.

## Values

A path has queue number one, a tree has queue number one and a cycle has queue number two. The complete graph \(K_n\) has queue number \(\lceil n/2\rceil\).

To check your understanding, order the vertices, compare the two patterns and layout a path.

Queues stack edges instead of drawing them on pages, and the forbidden pattern is nesting rather than crossing.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (queue layouts forbid nesting)

A $k$-queue layout orders the vertices on a spine and partitions the edges into $k$ queues, where two edges of one queue may not nest: there are no edges $ab$ and $cd$ in one queue with $a<c<d<b$. Then $\\mathrm{qn}(K_n)=\\lfloor n/2\\rfloor$, every tree has queue number $1$, and $\\mathrm{qn}(G)\\le\\mathrm{pw}(G)$ for the pathwidth.

## Proof

In a queue, edges may only be pairwise crossing, never nesting, so a set of $n/2$ pairwise nesting edges forces $n/2$ queues; in $K_n$ with the natural order the edges $(1,n),(2,n-1),\\dots$ pairwise nest, giving the lower bound. Trees admit a $1$-queue layout by rooting and ordering by a depth-first traversal, and the pathwidth bound is the theorem of Heath, Leighton and Rosenberg.

## Worked example

**Step 1.** Order the vertices of $K_4$ as $1,2,3,4$.
**Step 2.** The edges $14$ and $23$ nest, since $1<2<3<4$, so they need different queues.
**Step 3.** Two queues suffice: one for $12,13,14$ and one for $23,24,34$.

**Answer.** $\\mathrm{qn}(K_4)=2=\\lfloor4/2\\rfloor$.

**Check.** The pair $14,23$ is the only nesting pair, and splitting it across queues removes every nesting.

### Common mistake

Allowing nested edges in one queue, which is exactly what a stack (page) layout permits and a queue layout forbids.
