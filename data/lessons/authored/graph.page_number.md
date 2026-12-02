# The page number

The page number is the book thickness of a graph, the minimum number of pages in a book embedding.

## The definition

The page number \(p(G)\) is the smallest number of pages in a book embedding with the vertices on a line. It equals one for outerplanar graphs and grows with the density of the graph.

## Planar graphs

Every planar graph has page number at most four, and some planar graphs need four. The bound is a classical theorem, and three pages do not suffice in general.

## Values

A path has page number one, a cycle has two and a complete graph \(K_n\) has \(\lceil n/2\rceil\). Every tree has page number one because it is outerplanar.

To check your understanding, count the pages, state the planar bound and read a path.

Page number turns a drawing question into a bookkeeping question about how many half-planes are needed.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (page number of a graph family)

The page number (stack number) is the least $k$ for which the graph has a $k$-page book embedding; it equals the book thickness. Every planar graph has page number at most $4$, and $\\mathrm{pn}(K_n)=\\lceil n/2\\rceil$.

## Proof

The equality with book thickness is definitional. Yannakakis proved that every planar graph admits a four-page embedding, improving the earlier bound of seven, and the lower bound $\\lceil n/2\\rceil$ for $K_n$ follows because a single page holds an outerplanar graph, so at most $2n-3$ edges per page, and $\\binom n2/(2n-3)>n/2-1$.

## Worked example

**Step 1.** For $K_6$, the counting bound is $\\lceil15/9\\rceil=2$, but the sharper argument gives $\\lceil6/2\\rceil=3$.
**Step 2.** Three pages are needed since each page holds at most $2n-3=9$ edges and $15/9$ understates the true requirement when nesting is forbidden per page.
**Step 3.** A three-page layout exists, so $\\mathrm{pn}(K_6)=3$.

**Answer.** $\\mathrm{pn}(K_6)=3=\\lceil6/2\\rceil$.

**Check.** Nine edges per page over two pages allows $18\\ge15$, so the counting bound alone admits two pages; the obstruction is the non-outerplanarity of the required subgraphs.

### Common mistake

Treating the counting bound as exact, which it is not for complete graphs.
