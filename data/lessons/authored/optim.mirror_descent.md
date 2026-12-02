# Mirror descent

Projected gradient measures distance with the Euclidean norm. Mirror descent measures it with a divergence chosen for the feasible set, so a probability simplex or a positive cone is handled in its own geometry.

## The mirror map

The method maps the iterate to a dual space, takes a gradient step there, and maps back. The map is chosen so that the divergence between successive iterates is cheap and so that the feasible set becomes simple in the dual space.

## The regret bound

For a simplex the entropy divergence gives a regret that grows with the logarithm of the dimension rather than the dimension itself. That gap is the reason mirror descent appears in online learning and in experts problems.

## The trade

The right divergence can make a problem tractable and a wrong one makes every step an implicit subproblem. The divergence is part of the model, not an implementation detail.

To check your understanding, map to the dual space, use entropy on a simplex and match divergence to the set.

Mirror descent is gradient descent in the geometry that fits the constraint set, and the choice of divergence is where the method earns its advantage.

## Worked example

Minimise the linear function \(g^\top w = w_1 + 3w_2\) over the probability simplex in two dimensions, by mirror descent with the entropy potential and step \(\eta = 1\).

**Step 1.** The Bregman divergence of the negative entropy \(\psi(w) = \sum_i w_i \log w_i\) is the Kullback-Leibler divergence.

**Step 2.** The mirror step is \(w^+ = \arg\min_w\ \eta g^\top w + D_\psi(w, w^k)\), which for the simplex has the closed form \(w^+_i \propto w^k_i e^{-\eta g_i}\).

**Step 3.** From the uniform point \(w^0 = (0.5, 0.5)\), \(w^+ \propto (0.5 e^{-1}, 0.5 e^{-3}) = (0.1839, 0.0249)\).

**Step 4.** Normalising gives \((0.881, 0.119)\).

**Answer.** After one step the mass has moved toward the cheaper coordinate, and further steps concentrate it on coordinate 1, which is the true minimiser.

**Check.** The objective fell from \(0.5 + 1.5 = 2\) to \(0.881 + 0.357 = 1.238\), and the iterate remains in the simplex because the exponential weights are positive and normalised.

## Derivation

Mirror descent replaces the Euclidean quadratic in the proximal step by a Bregman divergence:
\[
w^{k+1} = \arg\min_w\ \eta\, g_k^\top w + D_\psi(w, w^k).
\]
Choosing \(\psi\) to match the geometry of the constraint set — negative entropy on the simplex, the log barrier on the orthant, the squared norm on the whole space — makes the step respect the set's shape instead of projecting onto it afterwards. The regret bound is \(O(\sqrt{T})\) for bounded gradients, with the constant depending on the diameter measured in the Bregman divergence rather than the Euclidean one, which is what makes it dimension-free for the simplex.

### Common mistake

Taking a Euclidean gradient step and then clipping negative coordinates. Clipping is not a projection onto the simplex, it is not the mirror step, and it distorts the direction of movement rather than reweighting it.
