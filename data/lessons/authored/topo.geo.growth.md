# Growth rates of groups

The growth function counts elements inside a ball of radius \(n\) in the Cayley graph. Abelian groups grow polynomially, free groups grow exponentially, and the degree is a quasi-isometry invariant.

## Abelian groups

The group \(\mathbb{Z}^n\) has polynomial growth of degree \(n\). The ball of radius \(r\) has roughly \(r^n\) elements.

## Products

Polynomial growth degrees add under direct product. The group \(\mathbb{Z}^n \times \mathbb{Z}^m\) has growth degree \(n + m\).

## Free groups

A free group of rank at least two has exponential growth. The number of reduced words of length \(n\) grows exponentially, because every generator may be followed by any generator except its inverse.

To check your understanding, read the dimension, add the degrees and recognise exponential growth.

Growth degree is the dimension of an abelian group seen from infinity.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller values and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem

**Theorem (growth is independent of the generating set).** Let $G$ be a finitely generated group with finite generating sets $S$ and $T$, and let $\beta_S(n)$ and $\beta_T(n)$ count the elements of word length at most $n$ with respect to each. Then there is a constant $C \ge 1$ with
$$\beta_T(n) \le \beta_S(Cn) \quad \text{and} \quad \beta_S(n) \le \beta_T(Cn)$$
for all $n \ge 0$. Hence the equivalence class of the growth function under this comparison (polynomial of a given degree, exponential, intermediate) is an invariant of $G$.

## Proof

Each element of $T$ is a word in $S^{\pm 1}$ of some length $\ell(t)$, and $T$ is finite, so $C = \max_{t \in T} \ell(t)$ is finite and at least $1$. Take $g \in G$ with $\ell_T(g) \le n$, and write $g = t_1 \cdots t_k$ with $k \le n$ and $t_i \in T^{\pm 1}$. Replacing each $t_i$ by a word of length at most $\ell(t_i) \le C$ in $S^{\pm 1}$ gives a word in $S^{\pm 1}$ of length at most $Cn$, so $\ell_S(g) \le Cn$. Therefore every element counted by $\beta_T(n)$ is counted by $\beta_S(Cn)$, giving $\beta_T(n) \le \beta_S(Cn)$, and the other inequality is the same argument with the roles exchanged.

## Worked example

Take $G = \mathbb{Z}^2$ with the standard generators and compute $\beta(n)$.

**Step 1.** By the previous lesson, $\ell(m,k) = |m| + |k|$.

**Step 2.** Count the pairs with $|m| + |k| \le n$. For each value $j = |m|$ with $0 \le j \le n$ there are $2$ choices of $m$ when $j > 0$ and $1$ when $j = 0$; given $j$, $k$ ranges over $2(n-j)+1$ values.

**Step 3.** So $\beta(n) = 2(n+1)^2 - 2(n+1) + 1 = 2n^2 + 2n + 1$.

**Step 4.** Compare with $G = F_2$, free on $a, b$: every vertex of its $4$-regular tree has $1 + 4 + 4\cdot 3 + \dots + 4\cdot 3^{n-1} = 2\cdot 3^n - 1$ vertices within distance $n$.

**Answer.** $\beta_{\mathbb{Z}^2}(n) = 2n^2 + 2n + 1$, of polynomial degree $2$, while $\beta_{F_2}(n) = 2 \cdot 3^n - 1$, which is exponential.

**Check.** At $n = 1$ the formula gives $2 + 2 + 1 = 5$, the origin plus four neighbours; the tree formula gives $2 \cdot 3 - 1 = 5$, the root plus four children. At $n = 2$: $8 + 4 + 1 = 13$ lattice points in the diamond, and $2 \cdot 9 - 1 = 17$ tree vertices.

### Counterexample

Growth is not defined without finite generation. Let $G$ be the direct sum $\bigoplus_{\mathbb{N}} \mathbb{Z}$, the group of finitely supported integer sequences, with the generating set $S$ consisting of all standard basis vectors. Every element of $S$ has word length $1$, but $S$ is infinite, so $\beta_S(1)$ is infinite and every finite ball contains infinitely many vertices. The comparison argument above fails exactly at the step where $\max_{t \in T}\ell(t)$ was assumed finite, and indeed an infinitely generated group has no growth type at all.
