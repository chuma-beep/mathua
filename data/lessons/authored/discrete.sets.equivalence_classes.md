# Equivalence classes

An equivalence relation partitions a set into classes of mutually related elements. The classes are disjoint, cover the set, and any member can represent its class.

## The three properties

Reflexivity, symmetry and transitivity are exactly what makes the classes partition the set. Dropping any one of them breaks the partition.

## The partition

Two classes are either identical or disjoint. If they shared an element, transitivity would relate every member of one to every member of the other.

## Quotients

The set of classes is the quotient set. A function on the quotient is well defined only when it gives the same value on every representative.

To check your understanding, check reflexivity, show classes cover and form the class set.

Equivalence classes are the set-theoretic version of identifying objects that behave the same. Well-definedness on a quotient is the recurring proof obligation.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (equivalence classes partition the set)

Let $\sim$ be an equivalence relation on a set $A$, that is reflexive, symmetric and transitive. Then the classes $[a] = \{x\in A : x\sim a\}$ are non-empty, pairwise disjoint, and their union is $A$.

## Proof

Non-emptiness: $a\sim a$ by reflexivity, so $a\in[a]$. Union: every $a$ lies in its own class. Disjointness: suppose $[a]\cap[b]\neq\varnothing$ and pick $c$ in the intersection. Then $c\sim a$ and $c\sim b$; symmetry gives $a\sim c$, and transitivity gives $a\sim b$. For any $x\in[a]$ we have $x\sim a\sim b$, so $x\in[b]$, hence $[a]\subseteq[b]$, and the same argument reverses the inclusion. Therefore intersecting classes are equal.

## Worked example

Take $A = \{0,1,\dots,7\}$ with $a\sim b$ meaning $a\equiv b \pmod 3$.

**Step 1.** Compute residues: $0,1,2,0,1,2,0,1$.

**Step 2.** Group equal residues: $\{0,3,6\}$, $\{1,4,7\}$ and $\{2,5\}$.

**Answer.** The three classes are $\{0,3,6\}$, $\{1,4,7\}$ and $\{2,5\}$, which are disjoint and cover all eight elements.

**Check.** Sizes $3+3+2 = 8 = |A|$, and no element appears twice.

### Common mistake

Accepting a relation that is reflexive and symmetric but not transitive, such as "shares a common factor greater than one" on $\{2,3,6\}$. Here $2\sim 6$ and $6\sim 3$ but $2\nsim 3$, so the classes $\{2,6\}$ and $\{3,6\}$ overlap without being equal, and they do not partition the set.
