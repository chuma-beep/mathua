# The compact-open topology

The compact-open topology studies the compact-open topology controls convergence of functions uniformly on compact sets. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Counting functions

Counting functions starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Evaluation

Evaluation carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Pointwise convergence

Pointwise convergence interprets the result and checks it against the definition. Compare with a second example and state what the answer means in the compact-open topology.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** Let $X$ and $Y$ be topological spaces with $Y$ locally compact Hausdorff, and give $C(X,Y)$ the compact-open topology. Then the evaluation map

$$e : C(X,Y) \times X \to Y, \qquad e(f, x) = f(x)$$

is continuous, and for every space $Z$ the exponential map

$$\Phi : C(X \times Z, Y) \to C(Z, C(X,Y)), \qquad \Phi(f)(z)(x) = f(x,z)$$

is a bijection, hence a homeomorphism when both sides carry the compact-open topology.

## Proof

For continuity of $e$, take $f \in C(X,Y)$, $x \in X$ and an open $V \ni f(x)$. By continuity of $f$ and local compactness of $Y$, choose a compact $K \subseteq X$ containing a neighbourhood of $x$ with $f(K) \subseteq V$; the set $\{g : g(K) \subseteq V\}$ is a compact-open neighbourhood of $f$, and $K$ is a neighbourhood of $x$, so $e$ maps a neighbourhood of $(f,x)$ into $V$.

For the exponential law, $\Phi(f)$ is continuous because $e \circ (\Phi(f) \times \mathrm{id})$ is continuous, using the continuity of $e$ just proved. Conversely, given $g : Z \to C(X,Y)$, define $f(x,z) = g(z)(x)$; continuity of $f$ follows because $g^{-1}$ of a compact-open set $\{h : h(K) \subseteq V\}$ is open in $Z$ and $K \times \{z\}$ is compact, and local compactness of $Y$ upgrades pointwise continuity in $z$ to joint continuity. The two constructions are inverse, so $\Phi$ is a bijection, and both directions are continuous, so it is a homeomorphism.

## Worked example

Let $X = [0,1]$, $Y = \mathbb{R}$, $Z = [0,1]$, and consider a continuous $f : [0,1]^2 \to \mathbb{R}$.

**Step 1.** For each $z$, the slice $x \mapsto f(x,z)$ is continuous, so $\Phi(f)(z) \in C([0,1],\mathbb{R})$.

**Step 2.** The map $z \mapsto \Phi(f)(z)$ is continuous in the compact-open topology, which on $C([0,1],\mathbb{R})$ is the topology of uniform convergence on compacta, that is, uniform convergence on $[0,1]$.

**Step 3.** By the theorem, $\Phi$ is a homeomorphism, so a path in $C([0,1],\mathbb{R})$ is the same thing as a continuous map $[0,1]^2 \to \mathbb{R}$.

**Answer.** Paths in the function space are exactly the homotopies of maps out of $[0,1]$, and the compact-open topology is the right one for that statement.

**Check.** A sequence $f_n \to f$ uniformly corresponds to $z_n = 1/n \to 0$ with $\Phi(f_{n})(z_n) \to \Phi(f)(0)$ in the function space, which is the statement that uniform convergence is continuity in the sup norm.

### Counterexample

Local compactness of $Y$ cannot be dropped. Take $Y = \mathbb{Q}$ and $X = \{*\}$, $Z = \mathbb{Q}$. Then $C(X,\mathbb{Q}) \cong \mathbb{Q}$ and the exponential map would say $C(\mathbb{Q},\mathbb{Q}) \cong C(\mathbb{Q}, C(\{*\},\mathbb{Q})) \cong C(\mathbb{Q},\mathbb{Q})$, which is fine, but the evaluation map $e : C(\mathbb{Q},\mathbb{Q}) \times \mathbb{Q} \to \mathbb{Q}$ fails to be continuous: the identity function in the first factor paired with a sequence of rationals converging to an irrational has no continuous control, since $C(\mathbb{Q},\mathbb{Q})$ with the compact-open topology is not locally compact and the neighbourhood argument above breaks.
