# Lusin's theorem

Lusin's theorem says a measurable function is continuous once a small set is removed. Measurability is almost continuity.

## Approximation by continuous functions

On a finite measure space, for every \(\varepsilon > 0\) there is a closed set \(F\) with \(\mu(E \setminus F) < \varepsilon\) such that the restriction of \(f\) to \(F\) is continuous. The function need not be continuous on the whole space.

## Closed sets

Take the indicator of the rationals on \([0,1]\). The irrationals contain a closed set \(F\) of measure 0.99, because the irrationals are a countable intersection of open sets. On \(F\) the indicator is identically 0, which is continuous. The discarded set has measure 0.01.

## Consequences

The theorem gives density of continuous functions in \(L^1\). Given an integrable \(f\) with \(|f| \le 1\) and \(\varepsilon = 0.01\), a continuous \(g\) with \(|g| \le 1\) agrees with \(f\) off a set of measure 0.01, so the integral of \(|f - g|\) is at most 0.02. Tietze's theorem then extends \(g\) from the closed set to the whole space.

Measurability is continuity up to a small set, and that reading is what lets continuous functions stand in for integrable ones.

## Theorem (Luzin's theorem)

Let $f : [a,b] \to \mathbb{R}$ be measurable and $\varepsilon > 0$. Then there is a closed set $F \subseteq [a,b]$ with $m([a,b]\setminus F) < \varepsilon$ such that $f|_F$ is continuous.

## Proof

By Littlewood's principle one approximates $f$ by simple functions and then by step functions; each step function is continuous off finitely many points. Precisely, choose a sequence of step functions converging to $f$ almost everywhere, apply Egorov to get uniform convergence off a small set, and remove the finitely many jump points of the approximating steps. The resulting closed set has $f$ equal to a uniform limit of continuous functions restricted to it, hence continuous there.

## Worked example

Apply Luzin to the Dirichlet function on $[0,1]$.

**Step 1.** $D$ is $1$ on the rationals and $0$ elsewhere.

**Step 2.** Take $F$ a closed set of measure below $\varepsilon$ containing no rationals, for instance a fat Cantor set inside the irrationals.

**Step 3.** On $F$ the function is identically $0$, hence continuous.

**Answer.** The restriction of $D$ to a closed set of almost full measure is continuous, though $D$ is discontinuous everywhere.

**Check.** The set $F$ is closed and has measure at least $1 - \varepsilon$ when the fat Cantor construction removes total length below $\varepsilon$, matching the theorem.

### Counterexample

The theorem does not make $f$ continuous, only continuous when restricted. The Dirichlet function is discontinuous at every point of $[0,1]$, since every interval contains both rationals and irrationals, yet each restriction to a suitable closed set is continuous. The removed set is small in measure and dense in the domain, which is why the global discontinuity survives.
