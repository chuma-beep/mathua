# Labelled trees

A **labelled tree** is a tree on a fixed vertex set, so two trees count as different when they use different edges even if they have the same shape. **Cayley's formula** counts them: there are \(n^{n-2}\) labelled trees on \(n\) given vertices.

## Counting labelled trees

For three vertices the formula gives \(3^1 = 3\), which is right: the three trees are the three choices of which vertex sits in the middle. For four vertices it gives \(4^2 = 16\), and the count includes the four path shapes and the twelve stars-with-a-tail arrangements.

The exponent \(n - 2\) is what makes the formula memorable, and the usual proof is a bijection rather than a count.

## Prüfer sequences

A **Prüfer sequence** is a string of \(n - 2\) labels from the \(n\) vertices. It is built from a tree by repeatedly deleting the smallest leaf and recording its neighbour; it is turned back into a tree by reversing the record.

The correspondence is a bijection between labelled trees and sequences of length \(n-2\) over an alphabet of size \(n\), so the count is \(n^{n-2}\) by counting sequences. The smallest-leaf rule is what makes the correspondence canonical: without a fixed deletion rule the map would not be well defined.

## Using the formula

For five vertices, \(5^3 = 125\) labelled trees; for six, \(6^4 = 1296\). The numbers grow fast enough that enumerating by hand is hopeless beyond five vertices, which is the point of a closed formula.

The formula also settles questions about random trees: if a tree is chosen uniformly, the Prüfer sequence is a uniform random string, so the degree of a vertex is one plus the number of times its label appears, a geometric distribution with mean approaching two for large \(n\).

## Theorem (Cayley's formula)

The number of labelled trees on $n$ vertices is $n^{n-2}$.

## Proof

A Prüfer code is a sequence of length $n-2$ over the labels, built by repeatedly deleting the smallest leaf and recording its neighbour. Decoding recovers the tree: take the first code entry and the smallest label absent from the code, join them, delete that label, and continue, finally joining the last two remaining labels. Both maps are mutually inverse, because at every deletion the removed vertex is exactly the smallest label not appearing in the remaining code. There are $n^{n-2}$ sequences of length $n-2$ over $n$ labels, so there are $n^{n-2}$ trees.

## Worked example

Count the labelled trees on four vertices and decode the code $(1,1)$.

**Step 1.** Cayley's formula gives $4^{4-2}=16$ trees on $\{1,2,3,4\}$.

**Step 2.** Decode $(1,1)$: the labels present are $\{1\}$, so the smallest absent label is 2. Join $1-2$, delete 2.

**Step 3.** The remaining code is $(1)$. Labels present: $\{1\}$; among the remaining vertices $\{1,3,4\}$ the smallest absent is 3. Join $1-3$, delete 3.

**Step 4.** Two vertices remain, 1 and 4, and they are joined.

**Answer.** The tree has edges $\{1,2\},\{1,3\},\{1,4\}$, the star centred at 1.

**Check.** Encoding that star: smallest leaf is 2, its neighbour is 1; next smallest leaf is 3, neighbour 1; the code is $(1,1)$, as decoded.

### Common mistake

$n^{n-2}$ counts labelled trees, not unlabelled shapes and not rooted trees. The star on four labels is one labelled tree out of 16, but there are only two unlabelled shapes (star and path) on four vertices.
