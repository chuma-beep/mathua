# The wedge product

The wedge product multiplies differential forms. It is bilinear and alternating, so a repeated direction vanishes and reversing the order changes the sign.

## The wedge of two one-forms

For one-forms a dx plus b dy and c dx plus d dy, the wedge product expands by distributivity. The dx wedge dx and dy wedge dy terms vanish because the product is alternating. The surviving coefficient of dx wedge dy is a d minus b c, the determinant of the coefficient matrix.

## Order reversal

The alternating rule says dy wedge dx equals negative dx wedge dy. Reversing the order of two one-forms therefore changes the sign of every coefficient. The magnitude stays the same, but the oriented result does not.

## Wedge products in three dimensions

In R3, a one-form has dx, dy and dz coefficients. The wedge of two one-forms has three independent coefficients, one for each coordinate plane. The dy wedge dz coefficient is b r minus c q. It is the same determinant pattern as a cross product.

The three sections form one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

## Theorem (the wedge product is graded-anticommutative)

For a $k$-form $\alpha$ and an $\ell$-form $\beta$, $\alpha \wedge \beta = (-1)^{k\ell} \beta \wedge \alpha$. Consequently $\alpha \wedge \alpha = 0$ whenever $k$ is odd. The product is bilinear and associative, and it satisfies the graded Leibniz rule $d(\alpha \wedge \beta) = d\alpha \wedge \beta + (-1)^k \alpha \wedge d\beta$.

## Proof

Both sides are alternating multilinear maps of $k + \ell$ vector arguments, so it suffices to test on coordinate vectors $e_{j_1}, \ldots, e_{j_{k+\ell}}$ in increasing order. Evaluating $\beta \wedge \alpha$ on those arguments uses the argument block $(j_{k+1}, \ldots, j_{k+\ell})$ first and then $(j_1,\ldots,j_k)$. Moving the first block past the second uses $k \ell$ adjacent transpositions, each introducing one sign change, so the two evaluations differ by $(-1)^{k\ell}$. For $k = \ell$ odd the factor is $(-1)^{k^2} = -1$, which together with bilinearity forces $\alpha \wedge \alpha = 0$.

## Worked example

Let $\alpha = dx + dy$ and $\beta = dx \wedge dz$ in $\mathbb{R}^3$.

**Step 1.** Distribute: $(dx + dy) \wedge (dx \wedge dz) = dx \wedge dx \wedge dz + dy \wedge dx \wedge dz$.

**Step 2.** The first term vanishes because $dx \wedge dx = 0$.

**Step 3.** In the second term swap $dy \wedge dx = - dx \wedge dy$, giving $- dx \wedge dy \wedge dz$.

**Answer.** $\alpha \wedge \beta = -\,dx \wedge dy \wedge dz$.

**Check.** Use graded anticommutativity directly: $k = 1$, $\ell = 2$, so $\alpha \wedge \beta = (-1)^{2} \beta \wedge \alpha = \beta \wedge \alpha$. And $\beta \wedge \alpha = dx \wedge dz \wedge (dx + dy) = dx \wedge dz \wedge dy = -\,dx \wedge dy \wedge dz$, matching.

### Common mistake

Assuming forms commute. A $1$-form and a $2$-form anticommute, and two $1$-forms anticommute; only even-degree forms commute with everything.
