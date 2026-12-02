# Prime and Maximal Ideals

Throughout this lesson $R$ is a commutative ring with identity. That convention matters, because the equivalences below read the quotient $R/I$, and the commutative setting is what makes $R/I$ a ring whose arithmetic reflects divisibility in $R$.

## Quotients that are domains or fields

An ideal $P$ is prime when $R/P$ is an integral domain, and an ideal $M$ is maximal when $R/M$ is a field. Multiplication in the quotient is $(a + P)(b + P) = ab + P$, so $ab \in P$ exactly when the product of the two classes is zero. Hence $P$ is prime exactly when $ab \in P$ forces $a \in P$ or $b \in P$.

## Worked: prime and maximal ideals of Z

1. $Z/(n)$ is isomorphic to $Z_n$, which is an integral domain exactly when $n$ is prime.
2. So the prime ideals of $Z$ are $(0)$ together with $(p)$ for each prime $p$.
3. Every nonzero prime ideal $(p)$ is maximal, because $Z_p$ is a field; the ideal $(0)$ is prime because $Z$ is a domain but is not maximal because $Z$ is not a field.

## Prime does not always mean maximal

A maximal ideal is always prime, since a field is an integral domain. The converse fails. In $Z[x]$ the ideal $(0)$ is prime but not maximal, and $(x)$ is prime because $Z[x]/(x)$ is isomorphic to $Z$, which is a domain but not a field. The two notions are kept distinct precisely because containment can continue past a prime ideal.

## Theorem (Prime ideals and integral domains)

An ideal $P \subsetneq R$ is prime if and only if $R/P$ is an integral domain. Every maximal ideal is prime.

## Proof

If $P$ is prime and $ab \in P$ then $a \in P$ or $b \in P$, so in $R/P$ a product of nonzero classes is nonzero, which is exactly the domain property together with $1 \ne 0$ inherited from $P \ne R$. Conversely, if $R/P$ is a domain and $ab \in P$, then the classes multiply to zero, so one of them is zero, meaning $a$ or $b$ lies in $P$. For maximality, $R/M$ is a field, and a field is a domain, so $M$ is prime.

## Worked example

Identify the prime ideals of $\mathbb{Z}$.

**Step 1.** The ideals are $n\mathbb{Z}$.

**Step 2.** $\mathbb{Z}/n\mathbb{Z}$ is a domain exactly when $n$ is prime or $n = 0$.

**Step 3.** So the prime ideals are $(p)$ for primes $p$ and $(0)$.

**Answer.** $\operatorname{Spec}\mathbb{Z} = \{(0)\} \cup \{(p) : p \text{ prime}\}$.

**Check.** Every nonzero prime is maximal, since $\mathbb{Z}/p\mathbb{Z}$ is a field, while $(0)$ is prime but not maximal because $\mathbb{Z}$ is not a field.

### Counterexample

Prime need not imply maximal, and the distinction is exactly the failure of the quotient to be a field. In $k[x,y]$ the ideal $(x)$ is prime, since the quotient is $k[y]$, a domain, but it is not maximal: $(x) \subsetneq (x,y)$, and the quotient by $(x,y)$ is $k$, a field. The containment chain shows maximality fails while primeness holds.
