# Book embeddings

A book embedding places the vertices on a line and draws each edge in one page without crossings, so the pages are half-planes sharing the spine.

## The definition

All vertices lie on a common line called the spine, and every edge lies in one of several half-planes called pages. Edges on the same page must not cross, and the book thickness is the least number of pages.

## Outerplanar graphs

A graph has book thickness one exactly when it is outerplanar, because one page is a half-plane with every vertex on the boundary. Trees are therefore one-page graphs.

## Complete graphs

The complete graph \(K_n\) has book thickness \(\lceil n/2\rceil\). The lower bound comes from the fact that at most one edge of a triangle can sit on each page between a fixed pair of spine positions.

To check your understanding, place vertices on the spine, draw one page and state the page count.

A book embedding is a planar drawing split across pages, and the page count measures how far the graph is from outerplanar.

## Theorem (book embeddings place vertices on a spine)

A $k$-page book embedding puts all vertices on a line (the spine) and draws each edge in one of $k$ half-planes (pages) without crossings. The book thickness $\\mathrm{bt}(G)$ satisfies $\\mathrm{bt}(G)\\ge\\lceil m/(2n-3)\\rceil$, $\\mathrm{bt}(K_4)=2$, and $\\mathrm{bt}(K_n)=\\lceil n/2\\rceil$.

## Proof

Edges in one page, together with the spine, form an outerplanar graph, which has at most $2n-3$ edges, so the counting bound holds. For $K_4$ one page would give an outerplanar graph on four vertices, but $K_4$ has six edges against the bound $2\\cdot4-3=5$, so two pages are needed and suffice. The general formula is the theorem of Bernhart and Kainen.

## Worked example

**Step 1.** $K_4$ has $m=6$ and $2n-3=5$, so $\\mathrm{bt}(K_4)\\ge2$.
**Step 2.** Put vertices in the order $1,2,3,4$: page one takes $12,14,23$ and page two takes $13,24,34$; neither page has a crossing.
**Step 3.** Hence $\\mathrm{bt}(K_4)=2=\\lceil4/2\\rceil$.

**Answer.** $\\mathrm{bt}(K_4)=2$ with the explicit two-page layout.

**Check.** In page one the edges $12,14,23$ share vertex 2 or are nested without an interior vertex conflict, and page two is symmetric, so no crossing occurs.

### Common mistake

Ignoring the spine order: a set of edges is outerplanar only for some order, and a bad order creates crossings that a better order avoids.
