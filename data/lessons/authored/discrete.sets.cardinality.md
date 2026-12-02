# Cardinality of finite sets

The cardinality of a finite set is its number of elements. Equality of cardinalities is witnessed by a bijection, which is the definition that generalises to infinite sets.

## Bijective definition

Two sets have the same cardinality when a bijection exists between them. For finite sets this reduces to counting.

## Sums and products

Cardinality is additive over disjoint unions and multiplicative over Cartesian products. Inclusion-exclusion corrects the overlap for non-disjoint unions.

## Subsets

A set of size \(n\) has \(2^n\) subsets and \(\binom{n}{k}\) subsets of size \(k\). These counts are the bridge to combinatorics.

To check your understanding, exhibit a bijection, add disjoint sizes and count all subsets.

Counting is the finite shadow of bijection. Once cardinality is defined by bijections, the same language extends to infinite sets without a new theory.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (cardinality of a union)

For finite sets $A$ and $B$,
$$|A\cup B| = |A| + |B| - |A\cap B|.$$

## Proof

Split $A\cup B$ into the three disjoint parts $A\setminus B$, $B\setminus A$ and $A\cap B$. Then
$|A| = |A\setminus B| + |A\cap B|$ and $|B| = |B\setminus A| + |A\cap B|$, so adding gives
$|A|+|B| = |A\setminus B| + |B\setminus A| + 2|A\cap B| = |A\cup B| + |A\cap B|$.
Rearranging proves the identity. The elements of $A\cap B$ were counted twice, once in each set, and subtracting them once repairs the double count. The same argument extends to three sets by subtracting each pairwise intersection and adding the triple one back.

## Worked example

In a class of 30 learners, 12 study French, 9 study Spanish and 4 study both.

**Step 1.** Identify the sets: $|F| = 12$, $|S| = 9$, $|F\cap S| = 4$.

**Step 2.** Apply the identity: $|F\cup S| = 12 + 9 - 4 = 17$.

**Step 3.** The learners studying neither language are $30 - 17 = 13$.

**Answer.** 17 study at least one language and 13 study neither.

**Check.** Count the French-only group $12-4 = 8$ and the Spanish-only group $9-4 = 5$. Then $8 + 5 + 4 = 17$, which agrees.

### Common mistake

Adding $|A| + |B|$ and forgetting the subtraction. Here that would report 21 learners, more than the 13 who actually study a language, and the total would exceed the class size.
