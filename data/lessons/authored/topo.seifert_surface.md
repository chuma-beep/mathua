# Seifert surfaces

Seifert surfaces studies a Seifert surface is an orientable surface whose boundary is a given link. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Genus

Genus starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Euler characteristic

Euler characteristic carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Boundary

Boundary interprets the result and checks it against the definition. Compare with a second example and state what the answer means in seifert surfaces.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem (Seifert).** Every oriented link $L \subset S^3$ bounds an orientable compact surface $\Sigma$ with $\partial \Sigma = L$. If a diagram of $L$ has $c$ crossings and Seifert's algorithm produces $s$ Seifert circles, then the resulting surface has genus
\[
g = \frac{c - s + 1}{2}
\]
and this is an upper bound for the Seifert genus of $L$.

## Proof

Orient the diagram. At each crossing, smooth the crossing so that the two strands are reconnected preserving orientation; this is the oriented smoothing. The result is a disjoint union of $s$ oriented simple closed curves, the Seifert circles. Fill each circle with a disc, and for each crossing attach a half-twisted band joining the two discs whose boundary arcs were smoothed, twisted according to the original crossing sign.

The result is an orientable surface: discs inherit the orientation of the plane, and bands are oriented so that the induced boundary orientation matches the link. Its boundary is the original link because the smoothing is reversed by the band.

Euler characteristic: the surface is a cell complex with $s$ discs and $c$ bands, each band a 1-cell attached along two intervals, so $\chi = s - c$. A compact orientable surface with one boundary component has $\chi = 2 - 2g$, hence
\[
2 - 2g = s - c \quad\Longrightarrow\quad g = \frac{c - s + 1}{2}.
\]
The genus of any Seifert surface is at least the minimal genus, so the construction gives an upper bound.

## Worked example

The trefoil with the standard three-crossing diagram.

**Step 1.** Orient the diagram and smooth all three crossings, obtaining $s = 2$ Seifert circles.

**Step 2.** Apply the formula: $g = (3 - 2 + 1)/2 = 1$.

**Step 3.** The surface is a once-punctured torus whose boundary is the trefoil.

**Answer.** The standard Seifert surface of the trefoil has genus 1, and in fact the trefoil has Seifert genus 1.

**Check.** The Alexander polynomial of the trefoil is $t^2 - t + 1$, whose degree is $2g = 2$, confirming genus 1.

### Counterexample

Seifert's algorithm does not always give minimal genus. For a diagram with many crossings of a link that is actually unknotted, the algorithm can produce a high-genus surface: the unknot drawn with a single kink gives $c = 1$, $s = 1$, so $g = (1 - 1 + 1)/2 = 1$, but the unknot bounds a disc. Seifert's construction is an upper bound, and the diagram, not the link, determines its output.
