# Picard's theorem

Picard's great theorem says an essential singularity omits at most one value in every neighbourhood. Picard's little theorem says a nonconstant entire function omits at most one value.

## Identify the exceptional value

The exponential function omits zero. A nonconstant entire function can omit at most one value. The omitted value is called the exceptional value.

## Count omitted values

At most one value can be omitted near an essential singularity. A function that omits two values cannot have an essential singularity there. The count is the key hypothesis.

## Apply Picard's theorem

Picard strengthens Casorati-Weierstrass from density to all but one value. It is used to classify entire functions and singularities. The theorem is existence-heavy and rarely gives a numerical value directly.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Little Picard)

A non-constant entire function assumes every complex value with at most one exception.

## Proof sketch

The proof rests on two facts about the modular function $\lambda$, which maps the upper half-plane onto $\mathbb{C}\setminus\{0,1\}$ and is a covering map with a discrete group of deck transformations.

Suppose an entire $f$ omits two values. After an affine change those values are $0$ and $1$. Since $\lambda$ is a covering of $\mathbb{C}\setminus\{0,1\}$, the map $f$ lifts to the upper half-plane, giving an entire $h$ with $\lambda \circ h = f$. The lift is defined by analytic continuation along paths, and the monodromy is trivial because $\mathbb{C}$ is simply connected.

Now $\lambda$ is periodic and its lift can be pushed through the exponential: the upper half-plane covers the punctured disc, so $h$ composed with the universal cover of the punctured plane gives an entire function omitting a value, a contradiction once the lift is shown to be bounded below by the covering's injectivity radius. The boundedness yields a constant by Liouville.

## Worked example

**Step 1.** The function $f(z) = e^{z}$ is entire and non-constant. It satisfies $e^{z} \ne 0$ for every $z$, because $|e^{z}| = e^{\operatorname{Re} z} > 0$.

**Step 2.** So $0$ is one omitted value. Picard allows exactly one.

**Step 3.** Check that no second value is omitted: solve $e^{z} = w$ for $w \ne 0$. Writing $w = re^{i\varphi}$, take $z = \ln r + i\varphi$, and then $e^{z} = r e^{i\varphi} = w$.

**Step 4.** Compare with $\sin z$, which omits nothing: for any $w$, the equation $\sin z = w$ has the solution $z = -i\log\left(iw + \sqrt{1-w^{2}}\right)$.

**Answer.** $e^{z}$ omits exactly one value, $0$, and attains every other value infinitely often (adding $2\pi i k$ to $z$); this is the extremal case that Picard's bound permits.

**Check.** The omitted value of $e^{z}$ is explained by the absence of a logarithm: a global logarithm would give $z = \log w$ for the omitted $w = 0$, and $\log$ has no finite value at $0$.

### Common mistake

Believing Picard forbids omitting any value, so that a non-constant entire function must be surjective. $e^{z}$ is the standard counterexample to that stronger claim: one exception is allowed, and it is attained.
