# The Four Color Theorem

## Colouring a Map

A proper coloring assigns colors so that adjacent vertices receive different colors. Planar graphs model maps, with regions as vertices and shared borders as edges. The four color theorem says that every planar graph can be colored with at most four colors.

The theorem is a bound, not an algorithm that always needs four colors. Many planar graphs need fewer, and some need exactly four. The statement is celebrated because it was the first major theorem proved with substantial computer assistance.

## The Four Color Bound

For a planar graph with n vertices, the guaranteed number of colors is the smaller of n and four. When n is at most three the complete graph K_n already needs n colors, so the bound cannot be improved. For n at least four, four colors always suffice.

The bound applies to simple planar graphs. Adding multiple edges or loops does not change the chromatic number in the usual vertex-coloring model, because those features do not create new adjacency between distinct vertices.

## Sharpness and Examples

The complete graph K_4 is planar and needs four colors, so the bound is sharp. Odd cycles need three colors, while even cycles need two. Complete graphs K_n with n at least five are not planar, which is why they do not contradict the theorem.

A quick way to practice the theorem is to compare the chromatic number of a family with the planar bound. The comparison shows both when the bound is tight and when a particular graph is far from needing all four colors.

## Theorem (the four colour theorem and the five colour bound)

Every planar graph is 4-colourable. The elementary weaker statement is that every planar graph is 5-colourable, and every planar graph is 6-colourable by degeneracy.

## Proof

For 6-colourability, Euler gives $m\le3n-6$ for $n\ge3$, so the average degree is below 6 and some vertex has degree at most 5. Remove it, colour the rest by induction, and give it a colour different from its at most five neighbours. The 5-colourable case replaces this by Kempe chains: if the removed vertex has five neighbours all differently coloured, two of them can be recoloured along an alternating path, freeing a colour. The four colour theorem needs the Appel-Haken discharge argument, later checked by Robertson, Sanders, Seymour and Thomas, and is not proved here.

## Worked example

Check the edge bound on the icosahedron.

**Step 1.** It has $n=12$ vertices and $m=30$ edges.

**Step 2.** The planar bound is $3n-6=36-6=30$.

**Step 3.** Equality holds, so every face is a triangle and the average degree is $2m/n=5$.

**Answer.** The icosahedron meets the edge bound exactly and is 4-colourable, with $\chi=4$.

**Check.** Average degree $60/12=5<6$, so the degeneracy argument gives a vertex of degree at most 5 as required.

### Common mistake

Quoting the four colour theorem as a proof of the five colour theorem, or forgetting the planarity hypothesis which the bound $3n-6$ needs.
