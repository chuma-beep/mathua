# Convex sets

A set is convex when the segment between any two of its points stays inside it. The definition is short, and it is the property that makes optimization tractable, because a convex feasible set plus a convex objective rules out the second valley. Testing convexity is therefore a routine check on a model, not an advanced topic.

## Testing a combination

Take two points in the set and a weight between zero and one, then form the weighted combination. The set is convex when the combination lies in the set for every such choice. A single pair whose segment leaves the set disproves convexity, so a counterexample is the efficient test. A proof needs an argument that covers all pairs, usually by showing the set is an intersection of half-spaces or a sublevel set of a convex function.

## Separating lines

When a point lies outside a closed convex set, a line separates the two, with the set on one side and the point on the other. The separating line is useful because it turns a membership question into a single linear inequality. For a polygon, the line can be chosen along a violated edge, and the distance from the point to that edge measures how far outside the point is.

## Convexity from a description

Several descriptions are immediately convex. A half-space is convex. An intersection of convex sets is convex. A ball, a box and a simplex are convex. A union of two disjoint disks is not, and a set with a hole is not, because a segment can cross the gap. Reading a description for unions and holes is the fastest way to decide the common cases.

Convexity is what licenses a local certificate to be a global one. Checking it early tells the modeller whether a fast method is valid or whether the problem needs a global search.

## Worked example

Show that \(S=\{(x_1,x_2): x_1>0,\ x_2>0,\ x_1x_2\ge 1\}\) is convex.

**Step 1. Take two points.** Let \(x,y\in S\) and let \(m=\tfrac12(x+y)\).

**Step 2. Bound the product.** By the arithmetic-geometric mean inequality, \(\tfrac12(x_1x_2+y_1y_2)\ge\sqrt{x_1x_2y_1y_2}\), and since both products are at least \(1\), the right side is at least \(1\).

**Step 3. Check the midpoint.** Also \(m_1m_2=\tfrac14(x_1+y_1)(x_2+y_2)\ge\tfrac14\left(\sqrt{x_1x_2}+\sqrt{y_1y_2}\right)^2\ge 1\), and \(m_1,m_2>0\).

**Answer.** \(m\in S\), so by the same argument with any weight \(t\in[0,1]\), the whole segment lies in \(S\).

**Check.** Take \(x=(1,1)\) and \(y=(4,0.25)\). Both are in \(S\), and the midpoint \((2.5,0.625)\) has product \(1.5625\ge 1\).

## Theorem

A set is convex exactly when it is closed under every weighted average of its points, and a convex set is closed under every average of any finite number of its points. The second claim follows from the first by induction.

### Common mistake

Testing one pair of points and concluding convexity. One inside segment proves nothing; only a single outside segment refutes, so a proof needs an argument that covers all pairs.
