# Characteristic Functions of Sums

**Sums:** the characteristic function of a sum of independent variables is the product of their characteristic functions, so convolution of distributions becomes multiplication of transforms.

## The product rule

For independent variables the expectation of the exponential of the sum factors into the product of the two expectations, because the exponential of a sum is the product of the exponentials and independence factors expectations. The transform of the sum is therefore the product of the two transforms. This is the single most useful property of the transform.

## Convolution becomes multiplication

The distribution of a sum of independent variables is the convolution of their distributions. Under the transform the convolution becomes an ordinary product, so hard convolution integrals are replaced by algebra. This is why the transform is the standard tool for sums, and why it is a Fourier transform in disguise.

## Without independence

When the variables are dependent the product rule fails and the joint transform is needed, evaluated along the diagonal where the two parameters agree. Factorisation of the joint transform is in fact equivalent to independence, which is a stronger statement than the vanishing of the covariance. Independence is exactly the hypothesis that makes the product rule available.

## Theorem (the product rule for sums)

If $X$ and $Y$ are independent, then $\varphi_{X+Y}(t)=\varphi_X(t)\varphi_Y(t)$ for every $t$. Conversely, if the joint characteristic function factorises as $\varphi_{X,Y}(s,t)=\varphi_X(s)\varphi_Y(t)$ for all $s,t$, then $X$ and $Y$ are independent.

## Proof

Independence makes $e^{itX}$ and $e^{itY}$ independent, so
$$\varphi_{X+Y}(t)=E[e^{itX}e^{itY}]=E[e^{itX}]E[e^{itY}]=\varphi_X(t)\varphi_Y(t).$$
For the converse, the joint transform is the Fourier transform of the joint law, and factorisation makes it the transform of the product of the marginals. Fourier inversion gives equality of the two joint laws, which is independence.

## Worked example

Let $X$ and $Y$ be independent Bernoulli variables with $P(1)=1/2$. Find the law of $X+Y$ from transforms.

**Step 1.** Each transform is $\varphi(t)=\tfrac12(1+e^{it})$.

**Step 2.** The sum has $\varphi_{X+Y}(t)=\tfrac14(1+2e^{it}+e^{2it})$.

**Step 3.** The coefficients are the masses: $P(0)=\tfrac14$, $P(1)=\tfrac12$, $P(2)=\tfrac14$.

**Answer.** $X+Y$ takes the values 0, 1 and 2 with probabilities $\tfrac14,\tfrac12,\tfrac14$.

**Check.** The three coefficients sum to one, and the middle coefficient is doubled because the sum equals one in two ways, which is the convolution seen in the transform.

### Common mistake

assuming the product rule for dependent variables. If $X$ and $Y$ are equal and Bernoulli with $P(1)=1/2$, the sum takes only the values 0 and 2, and its transform is $\tfrac12(1+e^{2it})$, not $\tfrac14(1+e^{it})^2$.
