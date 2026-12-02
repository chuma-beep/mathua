# Continua

Continua studies a continuum is a compact connected metric space. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## Connected unions

Connected unions starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## The continuum test

The continuum test carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Cut points

Cut points interprets the result and checks it against the definition. Compare with a second example and state what the answer means in continua.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem

**Theorem.** A continuous image of a continuum is a continuum.

## Proof

Let $X$ be a continuum, so $X$ is compact, connected and Hausdorff, and let $f : X \to Y$ be continuous. The image $f(X)$ is compact because continuous images of compact spaces are compact, and it is connected by the image theorem for connected spaces. A compact subspace of a Hausdorff space is closed, and the image inherits the Hausdorff property from $Y$ when $Y$ is Hausdorff; if $Y$ is only assumed to be a topological space, take $Y$ Hausdorff as part of the definition in use. Hence $f(X)$ is compact, connected and Hausdorff, that is, a continuum.

## Worked example

Let $X = [0,1]$ and $f : X \to \mathbb{R}^2$, $f(t) = (\cos 2\pi t, \sin 2\pi t)$.

**Step 1.** $[0,1]$ is compact and connected, and Hausdorff, so it is a continuum.

**Step 2.** $f$ is continuous, with continuous coordinate functions.

**Step 3.** The image is the unit circle $S^1$, because $f$ is surjective onto it and $f(0) = f(1) = (1,0)$.

**Answer.** $S^1$ is a continuum. It is compact as a closed bounded subset of $\mathbb{R}^2$ and connected as a continuous image of an interval.

**Check.** Cutting the circle at one point gives an open arc homeomorphic to $(0,1)$, which is not compact, so the closed loop rather than an arc is what compactness of the image produces here.

### Counterexample

"Continuum" does not mean "arc". The closed topologist's sine curve, the closure of $\{(x, \sin(1/x)) : 0 < x \le 1\}$ together with $\{0\} \times [-1,1]$, is compact, connected and metrizable, so it is a continuum. It is not path-connected, so it is not an arc, and no homeomorphism carries it onto $[0,1]$.
