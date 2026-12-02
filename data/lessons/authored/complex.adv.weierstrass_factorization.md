# The Weierstrass factorization theorem

The Weierstrass factorization theorem writes an entire function as a product over its zeros.

## List the zeros

The zeros of an entire function are isolated unless the function is identically zero. Their multiplicities are part of the data. The product must reproduce every zero with the correct order.

## Determine the order

The order of a zero is its multiplicity. A simple zero contributes one factor. A zero of order m contributes the factor raised to m.

## Build the product

The product uses elementary factors to make the infinite product converge. A finite number of zeros needs only the factors z minus z sub k. Infinitely many zeros need the exponential convergence factors.

A complete answer states the governing relation, substitutes the given values and reads the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question. The three sections are one chain, and the practice sequence asks one family from each section so the learner keeps the definition, the computation and the interpretation connected.

## Theorem (Weierstrass factorization)

Let $\{a_n\}$ be a sequence of nonzero complex numbers with $|a_n| \to \infty$, and let $m \ge 0$ be the order of the zero at $0$. Then there are integers $p_n \ge 0$ and an entire $g$ with
$$f(z) = z^{m} e^{g(z)} \prod_{n=1}^{\infty} \left(1 - \frac{z}{a_n}\right) E_{p_n}\!\left(\frac{z}{a_n}\right),$$
where $E_p(w) = (1-w)\exp\left(w + w^2/2 + \cdots + w^p/p\right)$ are the elementary factors, and the product converges normally. Concretely, choosing $p_n$ so that $\sum |z/a_n|^{p_n+1}$ converges on each compact set makes the product converge.

## Proof

The elementary factor satisfies $E_p(w) = 1 + O(|w|^{p+1})$ as $w \to 0$, because the exponential series cancels the first $p+1$ terms of $1-w$'s logarithm. Choosing $p_n$ with $\sum_n (r/|a_n|)^{p_n+1} < \infty$ for every $r$ makes $\sum_n \log E_{p_n}(z/a_n)$ converge normally on each disc $|z| \le r$.

Normal convergence of the logarithms gives a normally convergent product with zeros exactly at the $a_n$, each of the prescribed multiplicity. Dividing $f$ by that product leaves an entire function with no zeros, which equals $e^{g}$ for some entire $g$ because a zero-free entire function has an analytic logarithm: $g(z) = \int_0^z f'/f$ is well defined since the integrand is entire.

## Worked example

**Step 1.** Take $f(z) = \sin(\pi z)/(\pi z)$, which is entire with simple zeros at every nonzero integer and value $1$ at $0$.

**Step 2.** For simple zeros the natural choice is $p_n = 1$, and the product becomes
$$\frac{\sin \pi z}{\pi z} = \prod_{n=1}^{\infty}\left(1 - \frac{z^2}{n^2}\right).$$
Convergence holds because $\sum |z|^2/n^2 < \infty$ on every compact set.

**Step 3.** Check numerically at $z = 1/2$: the left side is $\dfrac{\sin(\pi/2)}{\pi/2} = \dfrac{2}{\pi} \approx 0.63662$.

**Step 4.** The right side is $\prod_{n\ge1}\left(1 - \dfrac{1}{4n^2}\right)$. Truncating at $n = 3$ gives $\tfrac34\cdot\tfrac{15}{16}\cdot\tfrac{35}{36} = 0.6836$, at $n=10$ about $0.6397$, approaching $0.6366$ as the tail contributes a factor like $1 - 1/(4n^2)$.

**Answer.** $\sin(\pi z)/(\pi z) = \prod_{n\ge1}(1 - z^2/n^2)$, with no exponential factor because the constant term is already $1$.

**Check.** Setting $z = 1/2$ and using $\sin(\pi/2) = 1$ reproduces Wallis's product $\pi/2 = \prod 4n^2/(4n^2-1)$.

### Common mistake

Using $p_n = 0$ for every zero. The product $\prod (1 - z/a_n)$ need not converge; the elementary factors exist precisely to repair that, and for the sine they collapse to the symmetric pairing $1 - z^2/n^2$.
