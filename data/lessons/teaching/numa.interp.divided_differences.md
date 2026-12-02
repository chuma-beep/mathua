# Newton's Divided Differences

**Divided differences:** the successive slopes that build the Newton form of the interpolant, which can be extended to a new node without rebuilding the earlier terms.

## Successive slopes

The first divided difference of two points is their slope. Higher divided differences divide the difference of two lower ones by the distance between the outer nodes. They generalise the idea of a derivative to data that are spread out, and the leading divided difference is the leading coefficient of the interpolant.

## Worked: a first difference

For the points one, two and four, eleven, the first divided difference is eleven minus two divided by four minus one, which is three. That slope is the coefficient of the first power in the Newton form of the interpolant. Further points add further terms without changing the ones already computed.

## The Newton form

The interpolant is the first value plus the first difference times the first distance plus the second difference times two distances, and so on. Because each term only involves the new node, a new point appends one term and leaves the rest untouched. This is the practical advantage of divided differences over the Lagrange construction.

## Theorem (Newton form from divided differences)

With $f[x_i]=y_i$ and $f[x_i,\dots,x_{i+k}]=\frac{f[x_{i+1},\dots,x_{i+k}]-f[x_i,\dots,x_{i+k-1}]}{x_{i+k}-x_i}$,
$$p(x)=f[x_0]+f[x_0,x_1](x-x_0)+\cdots+f[x_0,\dots,x_n]\prod_{j<n}(x-x_j).$$

## Proof

The recursion is exactly the coefficient condition that makes the Newton form reproduce each node in turn: adding the $k$-th term does not disturb the earlier nodes because it contains the factor $\prod_{j<k}(x-x_j)$, and at $x_k$ the remaining terms vanish except the newest, whose coefficient is forced by the value at $x_k$. Inducting gives the stated table.

## Worked example

**Step 1.** Nodes $1,2,4$ with values $2,3,9$.
**Step 2.** First differences: $1$ and $3$; second difference $(3-1)/(4-1)=2/3$.
**Step 3.** $p(x)=2+1(x-1)+\frac23(x-1)(x-2)$.

**Answer.** $p(x)=2+(x-1)+\frac23(x-1)(x-2)$, that is $\frac23x^2-\frac53x+3$.

**Check.** $p(4)=2+3+\frac23\cdot3\cdot2=9$ and $p(1)=2$, as required.

### Common mistake

subtracting in the wrong order within a divided difference, which flips every sign in the table.
