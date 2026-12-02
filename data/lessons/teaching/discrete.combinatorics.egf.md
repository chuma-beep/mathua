# Exponential Generating Functions

## Labelled Structures

An ordinary generating function encodes a sequence by placing the coefficient of x to the power n in front of x to the power n. This is natural when the objects are unlabelled and order matters only through size.

When the n positions are labelled, the natural encoding divides the coefficient by n factorial. The resulting series is an exponential generating function, and its coefficients count labelled structures.

The factorial denominator is bookkeeping for the labels, not part of the count itself.

## Standard Series

The exponential series has coefficient one over n factorial, so its exponential generating function is e to the power x. Multiplying the exponent by k multiplies the n-th coefficient by k to the power n.

The geometric series one over one minus x has ordinary coefficients all equal to one, so as an exponential generating function its n-th coefficient is n factorial.

Recognising these standard series lets you read off counts without expanding every term.

## Products and Selections

Multiplying exponential generating functions corresponds to labelling a structure by splitting the label set between two independent parts. This is the labelled analogue of the product rule for ordinary generating functions.

The coefficient of x to the power n over n factorial in a product is a sum of binomial choices, which is exactly the number of ways to allocate labels.

Use exponential generating functions when the objects are permutations, functions or other labelled arrangements, and ordinary generating functions when only sizes matter.

## Theorem (exponential generating functions encode labelled products)

Let $a_n$ count structures on a set of $n$ labels and $A(x)=\sum_{n\ge0}a_nx^n/n!$. Then the labelled product of two structures, in which the label set of size $n$ is split into two parts, is counted by the product $A(x)B(x)$.

## Proof

In $A(x)B(x)=\sum_n\Big(\sum_{k}\binom nk a_kb_{n-k}\Big)x^n/n!$, the inner sum counts exactly the ways to choose which $k$ labels carry the $A$-structure and which $n-k$ carry the $B$-structure. That is the definition of the labelled product. The same argument iterates, which is why a set of structures has generating function $\exp(A(x))$.

## Worked example

Derangements: permutations with no fixed point.

**Step 1.** A permutation is a set of cycles, and a cycle on $k\ge1$ labels has $(k-1)!$ arrangements, so its EGF is $\sum_{k\ge1}(k-1)!x^k/k!=\sum x^k/k=-\ln(1-x)$.

**Step 2.** A derangement is a set of cycles of length at least 2, whose EGF is $-\ln(1-x)-x$.

**Step 3.** Hence the derangement EGF is $D(x)=\exp(-\ln(1-x)-x)=\dfrac{e^{-x}}{1-x}$.

**Step 4.** Extracting coefficients: $D(x)=(1-x+x^2/2-x^3/6+\cdots)(1+x+x^2+x^3+\cdots)$, so $D_4/4!=1-1+\tfrac12-\tfrac16+\tfrac1{24}=\tfrac{9}{24}$.

**Answer.** $D_4=9$ derangements of four items.

**Check.** The exact formula $D_4=4!(1-1+1/2-1/6+1/24)=24\cdot9/24=9$ agrees, and listing shows the nine permutations without fixed points, for instance $(12)(34)$ and the six 4-cycles.

### Common mistake

Using ordinary generating functions for labelled objects ignores the binomial choice of labels. If the labels are distinguishable, the product must carry the factor $\binom nk$, which is what the $/n!$ scaling supplies.
