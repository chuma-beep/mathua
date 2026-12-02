# Quadratic residues

## Squaring pairs the residues

Squaring the non-zero residues modulo a prime sends a residue and its negative to the same square. So the squares come in from pairs of residues, and the number of distinct squares is the number of those pairs.

That pairing is the reason the set of quadratic residues is exactly half of the non-zero residues.

## Why exactly half

The residues split into pairs, one pair for each distinct square, and no square is shared between two pairs because a difference of squares factors. So the count of squares is the count of residues divided by two, which for a prime is one less than the prime over two.

For a composite modulus the argument fails in places, which is why the theory is stated for primes.

## The Legendre symbol

Whether a particular residue is a square is recorded by the Legendre symbol, which is one, minus one or zero. The symbol is the local question and the count is the global one, and the two are related by the fact that half the symbols are one.

That is why the symbol is multiplicative and why Gauss's lemma can compute it without enumerating the squares.

## Theorem (the number of quadratic residues modulo a prime)

Let $p$ be an odd prime. Exactly $(p-1)/2$ of the nonzero residue classes modulo $p$ are quadratic residues, and the same number are non-residues.

## Proof

Consider the map $x\mapsto x^2$ on the group $(\mathbb Z/p)^\times$ of order $p-1$. It is a homomorphism whose kernel is $\{\pm1\}$, of size 2. By the first isomorphism theorem the image has size $(p-1)/2$, and the image is precisely the set of nonzero quadratic residues. The remaining nonzero classes are the non-residues.

## Worked example

**Step 1.** Take $p=17$; the nonzero classes are $1,\dots,16$.

**Step 2.** Square $1,\dots,8$: $1,4,9,16,8,2,15,13$ (reducing mod 17: $25\equiv8$, $36\equiv2$, $49\equiv15$, $64\equiv13$).

**Step 3.** Squares of $9,\dots,16$ repeat the same eight values because $(17-x)^2\equiv x^2$.

**Answer.** There are 8 quadratic residues and 8 non-residues, and $8=(17-1)/2$.

**Check.** The residues $\{1,2,4,8,9,13,15,16\}$ are closed under multiplication: $2\cdot8=16$, $4\cdot13=52\equiv1$. The non-residues are $\{3,5,6,7,10,11,12,14\}$, also 8.

### Common mistake

Counting 0 as a nonzero residue, or concluding there are $(p-1)$ residues because each $x$ gives a square. The map is two-to-one, so the image is half the group.
