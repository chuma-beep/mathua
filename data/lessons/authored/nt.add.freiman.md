# Freiman's theorem

Freiman's theorem says that a set with small doubling is contained in a generalised arithmetic progression. Additive structure is geometric structure.

## Small doubling

If the sumset is at most a constant multiple of the set, the set has strong additive structure. The constant controls the dimension of the progression.

## The 3k minus 4 bound

A set of k integers with sumset of size at most 3k minus 4 lies in an interval of length at most 2k minus 3. The bound is sharp.

## Consequences

Freiman's theorem is a inverse theorem: it starts from a small sumset and concludes a progression. It underpins the structure theory of additive combinatorics.

To check your understanding, compare sizes, apply the bound and state the inverse.

Freiman's theorem inverts the sumset inequality, turning a counting hypothesis into a description of the set.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Freiman's $3k-4$ theorem)

If $A\subseteq\mathbb Z$ has $|A|=k\ge3$ and $|A+A|\le 3k-4$, then $A$ is contained in an arithmetic progression of length at most $2k-3$.

## Proof sketch

Order $A=\{a_1<\cdots<a_k\}$ and put $d=\gcd\{a_{i+1}-a_i\}$; after scaling assume $d=1$. Small doubling forces all differences to be multiples of a single small quantity: writing $A+A$ as the union of the $k$ translates $A+a_i$, the pigeonhole principle applied to the intervals $[a_1+a_i,\ a_k+a_i]$ shows that consecutive gaps are either all equal to $1$ or confined to two values. Iterating that structure gives an arithmetic progression of length at most $2k-3$ containing $A$. The bound $3k-4$ is sharp: the set $\{0,1,3,4\}$ has $|A|=4$, $|A+A|=7=3\cdot4-5$, and $\{0,1,3\}$ achieves $3\cdot3-4=5$ with $|A+A|=5$.

## Worked example

Let $A=\{1,2,3,5\}$, so $k=4$ and the threshold is $3k-4=8$.

**Step 1.** Compute the sumset. Pairwise sums give $2,3,4,5,6,7,8$, so $A+A=\{2,3,4,5,6,7,8\}$ and $|A+A|=7$.

**Step 2.** Since $7\le8$, the theorem applies.

**Step 3.** The promised progression has length at most $2k-3=5$, and indeed $A\subseteq\{1,2,3,4,5\}$.

**Answer.** $A$ lies in the progression $\{1,\dots,5\}$ of length 5.

**Check.** $|A+A|=7$ is two below the raw upper bound $2k-1=7$... precisely $2k-1=7$, so this set is already an interval-like set with doubling $7/4=1.75$.

### Common mistake

Reading the hypothesis as $|A+A|<3k-4$ or forgetting $k\ge3$. For $k=2$ every two-element set has $|A+A|=3=3k-3$, so the constant changes.
