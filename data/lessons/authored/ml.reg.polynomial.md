# Polynomial regression

Polynomial regression studies polynomial regression fits a linear model in powers of the input. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The design entry

The design entry starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## The degree

The degree carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## The prediction

The prediction interprets the result and checks it against the definition. Compare with a second example and state what the answer means in polynomial regression.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (polynomial regression is linear in its parameters)

Fitting $y=\sum_{j=0}^dw_jx^j$ is ordinary least squares on the design matrix with columns $x^j$; the model is nonlinear in $x$ but linear in $w$, so the closed form applies and the fitted function can oscillate wildly for large $d$.

## Proof

The prediction is a linear combination of the feature columns, so the normal equations apply unchanged. The oscillations come from the conditioning of the Vandermonde-like design: the columns $x^j$ become nearly dependent as $d$ grows, so the coefficients are poorly determined and the fitted curve interpolates the noise. Orthogonal polynomials or a penalty restore stability.

## Worked example

**Step 1.** Points from $y=x^2$ at $x=-2,-1,0,1,2$, so five points.
**Step 2.** A degree-2 fit recovers $w=(0,0,1)$ exactly.
**Step 3.** A degree-4 fit also passes through all five points but oscillates between them, with coefficients of size $10^{-1}$ in the high powers.

**Answer.** degree 2 is the correct model; degree 4 fits the same points with spurious curvature.

**Check.** Both have zero training error, so the training residual cannot distinguish them; only validation or a penalty can.

### Common mistake

choosing the degree by training error; every degree at least 4 fits five points exactly, so the comparison is degenerate.
