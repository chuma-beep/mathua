# Sample complexity of learning

Sample complexity is the number of examples needed to meet an error and confidence target. It converts a learning guarantee into a data requirement.

## The growth

The bound grows with the capacity and with \(1/\epsilon\). The confidence enters through a logarithm of \(1/\delta\).

## Finite classes

For a class of size \(N\) the bound is proportional to \(\log N\). Enumerating the class is not required, only counting it.

## Infinite classes

Infinite classes use VC dimension or Rademacher complexity in place of the logarithm. The shape of the bound stays the same.

To check your understanding, invert epsilon, count the class and replace the count.

Sample complexity is capacity divided by accuracy, with confidence on top.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller numbers and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (sample complexity grows with capacity and inverse square accuracy)

For a class of VC dimension $d$, uniform convergence at accuracy $\varepsilon$ and confidence $1-\delta$ holds once
$$m=O\Bigl(\frac{d\log(1/\varepsilon)+\log(1/\delta)}{\varepsilon^2}\Bigr),$$
so the dependence on capacity is linear and on accuracy inverse quadratic.

## Proof

Combine Sauer's bound $\Pi_{\mathcal H}(m)\le(em/d)^d$ with the union-bound argument: the deviation probability is at most $2\Pi_{\mathcal H}(m)e^{-2m\varepsilon^2}$, and requiring this below $\delta$ gives $2m\varepsilon^2\ge d\log(em/d)+\log(2/\delta)$. Solving for $m$ gives the stated order, with the logarithm absorbing the $m$ inside it.

## Worked example

**Step 1.** $d=50$, $\varepsilon=0.05$, $\delta=0.01$.
**Step 2.** $\log(20)=3.0$ and $\log100=4.6$.
**Step 3.** $m$ is of order $(50\cdot3.0+4.6)/0.0025=61{,}840$.

**Answer.** about $6.2\times10^4$ samples.

**Check.** Halving $\varepsilon$ quadruples the requirement, which is the inverse-quadratic dependence.

### Common mistake

quoting the sample complexity without the constants and treating it as an exact requirement; it is an upper bound with unspecified constants.
