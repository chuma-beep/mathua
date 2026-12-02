# Differential privacy

Differential privacy bounds how much one record can change the output distribution. The bound is a ratio of probabilities controlled by a privacy parameter.

## The definition

Neighbouring data sets must produce outputs whose probabilities differ by at most a factor \(e^\epsilon\). Smaller \(\epsilon\) means stronger privacy.

## The Laplace mechanism

Noise scaled by sensitivity over \(\epsilon\) gives \(\epsilon\)-differential privacy. The sensitivity is the largest change one record can cause.

## Composition

Running \(k\) mechanisms with parameters \(\epsilon_i\) costs at most their sum. Composition is why privacy budgets are spent carefully.

To check your understanding, compare neighbours, compute sensitivity and add the budgets.

Differential privacy is a worst-case guarantee per record.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Laplace mechanism achieves differential privacy)

A randomised mechanism $M$ is $(\varepsilon,\delta)$-differentially private if for neighbouring datasets $D,D'$ and every event $S$, $P(M(D)\in S)\le e^\varepsilon P(M(D')\in S)+\delta$. Adding Laplace noise of scale $\Delta f/\varepsilon$ to a query of sensitivity $\Delta f=\max_{D\sim D'}|f(D)-f(D')|$ gives $(\varepsilon,0)$-privacy.

## Proof

The ratio of Laplace densities at two points differing by at most $\Delta f$ is $e^{(|x| - |x-\Delta f|)/b}\le e^{\Delta f/b}=e^\varepsilon$ when $b=\Delta f/\varepsilon$. Since the mechanism's output distribution is the query value plus noise, the density ratio bound transfers directly to the event probability bound, which is the definition.

## Worked example

**Step 1.** Count query, sensitivity 1, $\varepsilon=1$.
**Step 2.** Noise scale $b=1$; the density ratio bound is $e^1=2.718$.
**Step 3.** For $\varepsilon=0.1$ the scale becomes $10$ and the ratio $1.105$.

**Answer.** noise scale 1 at $\varepsilon=1$ and 10 at $\varepsilon=0.1$.

**Check.** The ratio bound $e^\varepsilon$ is independent of the dataset, which is the guarantee: no output reveals much about any individual.

### Common mistake

clipping the data after adding noise; the sensitivity must be computed on the clipped range, and post-hoc clipping breaks the guarantee.
