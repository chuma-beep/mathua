# Graphs of Inverse Trigonometric Functions

**Inverse trigonometric graph:** the graph of an inverse trigonometric function is the original graph reflected across the line y equals x, restricted to the interval on which the original is one-to-one.

## Why the domain is restricted

The trigonometric functions repeat, so none of them is one-to-one on the whole line and none has an inverse there. Restricting the sine to the interval from minus ninety to ninety degrees makes it strictly increasing and therefore invertible, and the inverse sine takes values in exactly that interval. The cosine is restricted to the interval from zero to one hundred eighty degrees, where it decreases strictly, and the tangent to the open interval from minus ninety to ninety.

## Reading the three graphs

The inverse sine has domain from minus one to one and range from minus ninety to ninety, and its graph passes through the origin with vertical tangents at the endpoints. The inverse cosine has the same domain but range from zero to one hundred eighty, so it decreases from one hundred eighty at minus one to zero at one. The inverse tangent has the whole line as domain and the open interval from minus ninety to ninety as range, with horizontal asymptotes at both ends.

## Composition and caution

The inverse functions undo the originals only on the restricted interval: the sine of the inverse sine of a value returns the value, but the inverse sine of the sine of an angle returns the angle only when the angle lies in the restricted range. Outside that range the composition returns the coterminal angle inside the range, which is the reflection of the periodicity restriction. This is the same care that any inverse of a non-injective function requires.

## Theorem (Graphs of the inverse trigonometric functions)

The graph of $\arcsin$ is the reflection of the sine graph restricted to $[-\pi/2,\pi/2]$ across the line $y = x$; it has domain $[-1,1]$ and range $[-\pi/2,\pi/2]$. Similarly $\arccos$ has range $[0,\pi]$ and $\arctan$ has range $(-\pi/2,\pi/2)$ with horizontal asymptotes.

## Proof

An inverse function's graph is the reflection of the restricted original, because the point $(a,b)$ on the original corresponds to $(b,a)$ on the inverse. The domain and range are therefore swapped, and the branch choice fixes them. The asymptotes of arctangent come from the vertical asymptotes of tangent on its branch.

## Worked example

Sketch $\arccos x$ and identify its intercepts.

**Step 1.** At $x = 1$ the value is $0$; at $x = -1$ it is $\pi$.

**Step 2.** At $x = 0$ the value is $\pi/2$.

**Step 3.** The graph decreases from $\pi$ to $0$ over $[-1,1]$.

**Answer.** The curve passes through $(-1,\pi)$, $(0,\pi/2)$ and $(1,0)$.

**Check.** The reflections of $(0,1)$, $(\pi/2,0)$ and $(\pi,-1)$ on the cosine graph give exactly these points.

### Counterexample

Reflecting the full sine wave without restricting the branch does not give a function. The full graph fails the horizontal line test, so its reflection fails the vertical line test, and a single $x$ would have infinitely many arcsine values. The branch restriction is what makes the inverse a function at all.
