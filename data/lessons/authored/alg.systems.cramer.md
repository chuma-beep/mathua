# Cramer's rule for two equations

Cramer's rule solves a square linear system with determinants. For two equations in two unknowns, each unknown is a ratio of two determinants: the denominator is the determinant of the coefficient matrix, and each numerator replaces one column with the constants.

## Determinants as denominators

For the system \(ax+by=e\) and \(cx+dy=f\), the coefficient determinant is \(D=ad-bc\). It measures how much the two equations disagree about direction. If \(D\ne0\), the lines cross once and the system has a unique solution.

The same \(D\) sits under every unknown. Compute it once, carefully, and check its sign. A sign error in \(D\) changes both answers, which is why the determinant deserves its own line of work.

## Building the two numerators

Replace the \(x\)-column with the constants and keep the \(y\)-column: \(D_x=ed-bf\). Replace the \(y\)-column and keep the \(x\)-column: \(D_y=af-ec\). Then \(x=D_x/D\) and \(y=D_y/D\).

The pattern is column replacement, not row replacement. Mixing the two produces a plausible number that fails substitution. After computing, substitute both values into the original equations. One quick check catches most arithmetic slips.

## Singular systems

If \(D=0\), the denominator vanishes and Cramer's rule cannot produce a unique answer. The lines are parallel or identical. A zero determinant therefore does not always mean no solution; it means the system needs a different test.

Substitute to distinguish the two cases. A contradiction such as \(0=5\) means no solution. An identity such as \(0=0\) means infinitely many solutions. Cramer's rule is a tool for the unique case, and recognising when it does not apply is part of using it well.

## Theorem (Cramer's rule for two variables)

If $\det A=ad-bc\neq0$, the system $ax+by=e$, $cx+dy=f$ has
$$x=\frac{ed-bf}{ad-bc},\qquad y=\frac{af-ec}{ad-bc}.$$

## Proof

Multiply the first equation by $d$ and the second by $b$, then subtract: $(ad-bc)x=ed-bf$. The coefficient of $x$ is the determinant, nonzero by hypothesis, so division gives the first formula. Eliminating $x$ similarly, multiplying by $c$ and $a$, gives $(ad-bc)y=af-ec$.

## Worked example

Solve $3x+2y=7$, $x-y=1$ by Cramer's rule.

**Step 1.** $\det A=3(-1)-2(1)=-5$.

**Step 2.** $x=\dfrac{7(-1)-2(1)}{-5}=\dfrac{-9}{-5}=1.8$.

**Step 3.** $y=\dfrac{3(1)-7(1)}{-5}=\dfrac{-4}{-5}=0.8$.

**Answer.** $x=1.8$, $y=0.8$.

**Check.** $3(1.8)+2(0.8)=7$ and $1.8-0.8=1$.

### Common mistake

Replacing a column of $A$ in the numerator but keeping the same denominator sign, which flips the answer when the determinant is negative.
