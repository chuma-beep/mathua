# Stochastic gradient descent

Stochastic gradient descent studies stochastic gradient descent updates parameters from small random batches. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## One update

One update starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Minibatch gradient

Minibatch gradient carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The learning rate

The learning rate interprets the result and checks it against the definition. Compare with a second example and state what the answer means in stochastic gradient descent.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (stochastic gradient descent converges under a decaying step size)

With an unbiased gradient estimate $g_k$ of variance $\sigma^2$, the update $w_{k+1}=w_k-\eta_kg_k$ converges to a stationary point when $\sum\eta_k=\infty$ and $\sum\eta_k^2<\infty$; with a constant step the iterates settle in a neighbourhood of size $O(\eta\sigma^2)$.

## Proof

Expand the expected squared distance: $E\|w_{k+1}-w^*\|^2=\|w_k-w^*\|^2-2\eta_k(w_k-w^*)^{\mathsf T}\nabla f+\eta_k^2E\|g_k\|^2$. The first-order term is negative and proportional to $\eta_k$, the noise term is $\eta_k^2\sigma^2$, so the Robbins-Monro conditions make the total decrement summable while the increments vanish. With constant $\eta$ the two terms balance at a distance of order $\eta\sigma^2$.

## Worked example

**Step 1.** Full-batch gradient has norm 2; minibatch of 32 estimates it with standard error $0.5$.
**Step 2.** With $\eta=0.01$ the progress per step is $0.02$ and the noise contribution is $0.01^2\cdot0.25=2.5\times10^{-5}$.
**Step 3.** Halving $\eta$ halves the progress but quarters the noise floor.

**Answer.** progress $0.02$ per step against a noise floor of $2.5\times10^{-5}$.

**Check.** At $\eta=0.001$ the noise floor falls to $2.5\times10^{-7}$, which is why the final phase of training uses a small step.

### Common mistake

decaying the step too fast; if $\sum\eta_k$ converges the iterates stop before reaching the optimum.
