# The polarization identity

The polarization identity recovers a symmetric bilinear form from its quadratic form. It expresses the pairing of two vectors as a combination of four squared norms.

## Identity

The pairing of x and y is one quarter of the sum of four quadratic values with signs. The four terms are the norms of x plus y, x minus y, x plus iy and x minus iy in the complex case.

## Real case

Over the reals two terms suffice: one quarter of the difference of the squared norms of x plus y and x minus y.

## Consequences

Polarisation shows that a norm coming from an inner product determines that inner product. It also proves that isometries preserving the norm preserve the pairing.

To check your understanding, write the four terms, use two norms and recover the pairing.

Quadratic data and symmetric bilinear data are interchangeable away from characteristic two.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (polarization recovers the bilinear form)

Over a field of characteristic not two, a quadratic form $Q$ determines a unique symmetric bilinear $B$ with $Q(v)=B(v,v)$:
$$B(u,v)=\tfrac12\bigl(Q(u+v)-Q(u)-Q(v)\bigr).$$

## Proof

Expanding $Q(u+v)=(u+v)\cdot(u+v)$ in the associated symmetric form gives $Q(u+v)=Q(u)+Q(v)+2B(u,v)$, since $B(u,v)=B(v,u)$; solving for $B$ gives the formula. Uniqueness holds because any symmetric $B'$ with $B'(v,v)=Q(v)$ satisfies the same identity after expanding $Q(u+v)$, forcing $B'=B$.

## Worked example

Take $Q(x,y)=x^2+2xy+3y^2$.

**Step 1.** $Q(u)$ with $u=(1,0)$ is 1, and $Q(v)$ with $v=(0,1)$ is 3.

**Step 2.** $Q(u+v)=Q(1,1)=1+2+3=6$.

**Step 3.** $B(u,v)=\frac12(6-1-3)=1$, so the cross coefficient is 1 and the symmetric matrix is $\begin{pmatrix}1&1\\1&3\end{pmatrix}$.

**Answer.** $B$ has matrix $\begin{pmatrix}1&1\\1&3\end{pmatrix}$.

**Check.** $\begin{pmatrix}1&1\end{pmatrix}\begin{pmatrix}1&1\\1&3\end{pmatrix}\begin{pmatrix}1\\1\end{pmatrix}=1+1+1+3=6$.

### Common mistake

Using the factor $\frac14$ with the sum $Q(u+v)-Q(u-v)$, which belongs to the alternating case and is not valid in characteristic two.
