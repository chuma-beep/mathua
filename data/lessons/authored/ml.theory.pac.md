# PAC learning

Probably approximately correct learning asks for a hypothesis that is close to the best in the class with high probability. The sample complexity states how much data that guarantee needs.

## The guarantee

The learner returns a hypothesis with error at most \(\epsilon\) with probability at least \(1-\delta\). Both parameters are chosen by the user.

## The sample bound

For a finite class the bound grows like \(\log|H|/\epsilon\) plus a confidence term. The dependence on \(\epsilon\) is inverse, not inverse square.

## Realizability

When the class contains a perfect hypothesis the bound improves. The agnostic case pays for the possibility that no hypothesis fits.

To check your understanding, name epsilon, count the class and assume a perfect fit.

PAC learning converts a desired error and confidence into a sample size.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (PAC learning bounds the sample complexity)

A finite class $\mathcal H$ is PAC learnable with sample complexity
$$m\ge\frac{\log|\mathcal H|+\log(1/\delta)}{2\varepsilon^2},$$
since a union bound over $|\mathcal H|$ applications of Hoeffding gives uniform convergence with probability $1-\delta$.

## Proof

For a single hypothesis Hoeffding gives a deviation bound of $2e^{-2m\varepsilon^2}$. Taking a union bound over $|\mathcal H|$ hypotheses multiplies by $|\mathcal H|$, and requiring the result to be at most $\delta$ gives $2|\mathcal H|e^{-2m\varepsilon^2}\le\delta$, which rearranges to the stated $m$. The resulting learner outputs any hypothesis with zero empirical error.

## Worked example

**Step 1.** $|\mathcal H|=1000$, $\varepsilon=0.1$, $\delta=0.05$.
**Step 2.** $\log1000=6.908$ and $\log20=2.996$.
**Step 3.** $m\ge(9.904)/(0.02)=495.2$, so 496 samples.

**Answer.** 496 samples suffice for these parameters.

**Check.** The logarithmic dependence on $|\mathcal H|$ and on $1/\delta$ is what makes the bound practical for large classes.

### Common mistake

applying the finite-class bound to an infinite class; the union bound is over infinitely many hypotheses and gives nothing.
