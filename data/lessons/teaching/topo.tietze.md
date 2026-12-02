# Tietze Extension Theorem

**Tietze extension:** If $X$ is normal and $A$ is closed in $X$, every continuous $f:A\to[0, 1]$ (or $\mathbb{R}$) extends to a continuous $F:X\to[0, 1]$ with $F=f$ on $A$. This extension property characterizes normality.

## Worked: extending from two points

Extend $f(0)=0$, $f(1)=1$ from $A=\{0, 1\}$ to all of $\mathbb{R}$:

1. $A$ is finite, hence closed, and $\mathbb{R}$ is normal, so Tietze applies.
2. On [0, 1] set $F(x)=x$, matching both prescribed values.
3. Extend constantly outside: $F=0$ left of 0 and $F=1$ right of 1, continuous at the joints.

So the two prescribed values grow into a global continuous function agreeing on $A$.

## Worked: Urysohn as a corollary

Derive Urysohn's lemma from Tietze:

1. Take disjoint closed $A_0, A_1$; their union $A=A_0$ union $A_1$ is closed.
2. Define $f=0$ on $A_0$ and $f=1$ on $A_1$, continuous on $A$ since the pieces are separated.
3. Tietze extends $f$ to $F$ on all of $X$: exactly the Urysohn separator.

So Urysohn's lemma is the two-set special case of Tietze extension.

## When the subset is not closed

Try extending from $A=\mathbb{Q}$ inside $\mathbb{R}$:

1. $A$ is not closed: irrationals are limit points outside it.
2. A bounded continuous $f$ on $\mathbb{Q}$ can oscillate toward different limits at an irrational boundary point.
3. No continuous global $F$ can match all such $f$ at once, so extension fails in general.

So closedness is essential: Tietze needs the subset to contain its limit points.

## Theorem

**Theorem (Tietze extension).** Let $X$ be normal, $A \subseteq X$ closed, and $f : A \to [0,1]$ continuous. Then $f$ extends to a continuous $F : X \to [0,1]$.

## Proof

It suffices to handle the target $[-1,1]$, since an affine change of coordinates moves between the two.

Set $f_0 = f$ and suppose $f_n : A \to [-1/3^n, 1/3^n]$ is continuous. The sets
$$ A_+ = \{a : f_n(a) \ge 1/3^{n+1}\}, \qquad A_- = \{a : f_n(a) \le -1/3^{n+1}\} $$
are disjoint closed subsets of $A$, hence of $X$ because $A$ is closed. By Urysohn's lemma there is $g_n : X \to [-1/3^{n+1}, 1/3^{n+1}]$ with $g_n = 1/3^{n+1}$ on $A_+$ and $g_n = -1/3^{n+1}$ on $A_-$. Then $f_{n+1} = f_n - g_n$ satisfies $|f_{n+1}| \le (2/3)|f_n|$ on $A$, so $|f_{n+1}| \le (2/3)^{n+1}$.

Let $F = \sum_{n \ge 0} g_n$. The series converges uniformly because $|g_n| \le 3^{-(n+1)}$ and $\sum 3^{-(n+1)} = 1/2$, so $F$ is continuous with $|F| \le 1/2$; rescaling gives the interval $[-1,1]$. On $A$, the telescoping sum $\sum g_n = \lim (f_0 - f_{n+1}) = f$, because $f_{n+1} \to 0$ uniformly. $\square$

## Worked example

Extend $f : \{0\} \cup \{1\} \to [0,1]$ with $f(0)=0$, $f(1)=1$ to all of $\mathbb{R}$.

**Step 1.** $A=\{0,1\}$ is closed and $f$ is continuous on it (every function on a discrete subspace is).

**Step 2.** The obvious candidate is $F(x) = 0$ for $x \le 0$, $F(x)=x$ for $0\le x \le 1$, $F(x)=1$ for $x \ge 1$.

**Step 3.** $F$ is continuous, agrees with $f$ on $A$, and takes values in $[0,1]$.

**Answer.** The clamped identity extends $f$.

**Check.** Run one step of the proof: on $A_+ = \{1\}$ and $A_- = \{0\}$, $g_0(x) = x$ clamped to $[-1/3,1/3]$; the remainder $f - g_0$ has size at most $2/3$, matching the geometric decay.

### Counterexample

Closedness of $A$ is essential. Let $A=(0,1]$, which is not closed in $\mathbb{R}$, and $f(x)=1/x$, continuous on $A$. Any continuous extension to $\mathbb{R}$ would have to keep $F(x)$ near $1/x$ for small positive $x$, so $F$ would be unbounded near $0$ and could not be continuous at $0$. So a continuous function on a non-closed set need not extend.
