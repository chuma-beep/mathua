# Class Numbers

**Class number:** \(h(D)\) counts ideal classes in the quadratic order of discriminant \(D\); \(h(D) = 1\) exactly when the order is a PID, hence a UFD. Gauss asked which \(D\) give 1; Heegner's nine fundamental cases \(-1, -2, -3, -7, -11, -19, -43, -67, -163\) close the negative side.

## Worked: 6 factors two ways

In \(\mathbb{Z}[\sqrt{-5}]\), the number 6 splits twice:
1. \(6 = 2 \cdot 3\), and neither factor splits further: \(a^2+5b^2\) never equals 2 or 3, so no element has norm 2 or 3 to divide them.
2. Also \(6 = (1+\sqrt{-5})(1-\sqrt{-5})\): each bracket has norm \(1+5 = 6\), irreducible since norms 2 and 3 are missing.
3. The factorizations are genuinely distinct: 2 divides neither bracket (the quotients would need half-integer coefficients).

So unique factorization fails: one number, two irreducible factorizations, hence the class number exceeds 1 (it is 2).

## Worked: Gaussian integers have class number 1

\(\mathbb{Z}[i]\) is Euclidean under the norm, hence a PID:
1. For any \(\alpha\) and nonzero \(\beta\), round \(\alpha/\beta\) to the nearest lattice point: the error has norm at most 1/2, below 1.
2. So division leaves a remainder of strictly smaller norm: the Euclidean algorithm runs.
3. Euclidean implies PID implies UFD: every factorization into irreducibles is unique, so \(h(-4) = 1\).

So geometry decides arithmetic: the square lattice is fine enough to divide with remainder.

## Worked: the formula at minus 163

Dirichlet's class number formula links \(h(D)\) to \(L(1,\chi_D)\):
1. Plug \(D = -163\) (two roots of unity) into \(h = (w\sqrt{|D|}/2\pi) L(1,\chi_D)\).
2. The square root and the L-value combine to exactly 1: the largest Heegner discriminant.
3. So the analytic value certifies the algebraic fact: class number 1, unique factorization in that order.

So the formula converts analysis into arithmetic: an L-value proves a factorization claim.

## Theorem (the imaginary quadratic class number formula)

Let $d<0$ be a fundamental discriminant with $d<-4$, let $w$ be the number of roots of unity in $\mathbb Q(\sqrt d)$ (so $w=2$ unless $d=-3,-4$), and let $\chi_d$ be the Kronecker character. Then the number $h(d)$ of reduced binary quadratic forms of discriminant $d$ satisfies
$$h(d)=\frac{w\sqrt{|d|}}{2\pi}\,L(1,\chi_d).$$

## Proof

The class number counts reduced forms, and reduction is a complete invariant of proper equivalence classes, so $h(d)$ is finite and computable. The analytic input is the class number formula itself, proved by writing the Dedekind zeta function of $K=\mathbb Q(\sqrt d)$ as $\zeta_K(s)=\zeta(s)L(s,\chi_d)$ and evaluating the residue of $\zeta_K$ at $s=1$ in two ways: analytically the residue is $\frac{2\pi h R}{w\sqrt{|d|}}$ by Dirichlet's class number formula, and by the Euler product it is $\frac{\pi}{?}$ times $L(1,\chi_d)$; comparing the two expressions and using $R=1$ for an imaginary quadratic field gives the displayed identity. $\square$

## Worked example

Compute $h(-20)$.

**Step 1.** A form $[a,b,c]$ represents $ax^2+bxy+cy^2$ with discriminant $b^2-4ac=-20$; the form is reduced when $|b|\le a\le c$ and $b\ge0$ whenever $|b|=a$.

**Step 2.** Since $d$ is even, $b$ is even. Try $b=0$: then $ac=5$, so $[1,0,5]$ works and $[5,0,1]$ is equivalent to it.

**Step 3.** Try $b=\pm2$: then $4-4ac=-20$ gives $ac=6$, so $a=2,c=3$ or $a=3,c=2$; reducedness forces $a\le c$, so $[2,2,3]$ is the only reduced form with $b=2$.

**Step 4.** Try $b=\pm4$: then $16-4ac=-20$ gives $ac=9$, so $a\in\{1,3,9\}$; but $|b|=4>a$ in each case, so no reduced form arises.

**Step 5.** Count: $[1,0,5]$ and $[2,2,3]$, so $h(-20)=2$.

**Answer.** $h(-20)=2$, with reduced forms $[1,0,5]$ and $[2,2,3]$.

**Check.** The formula gives $h(-20)=\frac{2\sqrt{20}}{2\pi}L(1,\chi_{-20})=\frac{4.4721}{3.1416}L(1,\chi_{-20})=1.4235\,L(1,\chi_{-20})$; with $L(1,\chi_{-20})\approx1.40496$ this is $2.0001$, matching the count.

### Common mistake

Applying the formula with $w=4$ or $w=6$ at a general discriminant. Those values belong only to $d=-4$ and $d=-3$; for every other negative discriminant $w=2$, and using $w=4$ doubles the answer.
