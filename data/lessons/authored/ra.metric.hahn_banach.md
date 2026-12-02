# The Hahn-Banach theorem

Hahn-Banach extends a bounded functional from a subspace to the whole space without increasing its bound. It is the main existence tool for linear functionals.

## Extension of functionals

Let \(f\) be linear on a subspace \(M\) of a real vector space and let \(p\) be a seminorm with \(f(x) \le p(x)\) on \(M\). Then \(f\) extends to \(F\) on the whole space with \(F \le p\) everywhere. On \(M = \{(x,0)\}\) in \(\mathbb{R}^2\) take \(f(x,0) = 3x\) and \(p(x,y) = 4\sqrt{x^2+y^2}\). The bound holds since \(3|x| \le 4|x|\), and \(F(x,y) = 3x\) extends it.

## The dominated form

The domination is what keeps the extension bounded. A functional bounded by \(L\|x\|\) on \(M\) extends with the same bound \(L\). The extension is generally not unique: on \(\mathbb{R}^2\) the functionals \(3x + cy\) all extend \(f\) and all respect the bound when \(|c| \le \sqrt{7}\).

## Separation

A point outside a closed subspace can be separated from it. If \(x_0 \notin M\) and \(M\) is closed, there is a functional vanishing on \(M\) with \(F(x_0) = 1\). This is the geometric form, and it is what proves that a nonzero vector has a nonzero functional detecting it.

Hahn-Banach builds a functional from local data, and the seminorm bound is the only constraint the extension must respect.

## Theorem (Hahn–Banach, analytic form)

Let $X$ be a real vector space, $p : X \to \mathbb{R}$ sublinear, $Y \subseteq X$ a subspace, and $f : Y \to \mathbb{R}$ linear with $f(y) \le p(y)$ on $Y$. Then $f$ extends to a linear $\tilde f$ on $X$ with $\tilde f(x) \le p(x)$ everywhere. In particular a bounded functional on a subspace of a normed space extends with the same norm.

## Proof

First extend by one dimension: for $z \notin Y$ define $\tilde f(y + tz) = f(y) + t c$, and the constraint holds for all $t$ exactly when $c$ satisfies $\sup_{y'}\left(f(y') - p(y' - z)\right) \le c \le \inf_{y}\left(p(y + z) - f(y)\right)$, an interval that is nonempty because $f(y') + f(y) = f(y'+y) \le p(y' + y) \le p(y' - z) + p(y + z)$. Order the pairs $(Y, f)$ by extension and apply Zorn's lemma; every chain has the union as an upper bound, so a maximal element exists, and it must be defined on all of $X$. The norm statement follows by taking $p(x) = \|f\|\|x\|$.

## Worked example

Extend the functional $f(x_1, x_2, 0) = x_1 + x_2$ from the plane $x_3 = 0$ to $\mathbb{R}^3$ with norm at most $\sqrt2$.

**Step 1.** On the plane $\|f\| = \sqrt2$, attained at $(1,1,0)/\sqrt2$.

**Step 2.** Try $\tilde f(x) = x_1 + x_2$, ignoring $x_3$.

**Step 3.** Then $|\tilde f(x)| \le \sqrt{2}\sqrt{x_1^2 + x_2^2} \le \sqrt2\|x\|$, so the norm is preserved.

**Answer.** $\tilde f(x_1,x_2,x_3) = x_1 + x_2$ is a norm-preserving extension.

**Check.** At $x = (1,1,0)/\sqrt2$ the value is $\sqrt2$ with $\|x\| = 1$, so the bound is attained and cannot be improved.

### Counterexample

The extension is not unique, so any claim of a canonical one is false. On $\mathbb{R}^2$ take $Y$ the $x_1$-axis and $f(t,0) = t$. Both $\tilde f_1(x) = x_1$ and $\tilde f_2(x) = x_1 + x_2$ extend $f$, and both have norm $\sqrt2$ on $\mathbb{R}^2$ with the Euclidean norm. Hahn–Banach guarantees existence and the norm bound, never uniqueness.
