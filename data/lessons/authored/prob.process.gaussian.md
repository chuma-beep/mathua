# Gaussian processes

Gaussian processes belongs to probability_theory.processes. This lesson separates the idea into three question families: covariance kernel, finite-dimensional distribution and conditional mean. Each section names the object, shows the computation and states how to check the result.

## Covariance kernel

The first family asks for covariance kernel. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Finite-dimensional distribution

The second family asks for finite-dimensional distribution. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Conditional mean

The third family asks for conditional mean. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood gaussian processes, not just memorised a formula.

## Theorem (mean and covariance determine the law)

A real-valued process \((X_t)_{t\in T}\) is Gaussian when every finite linear combination \(\sum_{i=1}^{n}a_iX_{t_i}\) is normally distributed. Such a process is determined by its mean function \(m(t)=E[X_t]\) and its covariance function \(K(s,t)=\operatorname{Cov}(X_s,X_t)\). The function \(K\) must be positive semidefinite:
\[
\sum_{i,j=1}^{n}a_ia_jK(t_i,t_j)\ge0
\]
for all finite choices of \(t_i\) and real \(a_i\).

## Proof

If the finite-dimensional vector \((X_{t_1},\dots,X_{t_n})\) is multivariate normal, then every linear combination of its entries is normal, so the condition is necessary. Conversely, if every linear combination is normal, then the vector has a multivariate normal law by definition, and its mean vector and covariance matrix are built from \(m\) and \(K\).

For positive semidefiniteness, a linear combination \(Y=\sum_i a_iX_{t_i}\) has
\[
\operatorname{Var}(Y)=\sum_{i,j}a_ia_j\operatorname{Cov}(X_{t_i},X_{t_j})
=\sum_{i,j}a_ia_jK(t_i,t_j)\ge0.
\]
A variance is never negative, so \(K\) is positive semidefinite. Once \(m\) and \(K\) are fixed, every finite-dimensional normal law is fixed, and those laws determine the process law.

## Worked example

The Brownian bridge is \(X_t=B_t-tB_1\) for \(t\in[0,1]\). Its covariance function is
\[
K(s,t)=\min(s,t)-st.
\]
Write the covariance matrix at \(t_1=1/4\), \(t_2=1/2\), \(t_3=3/4\).

Compute the diagonal entries first:
\[
K(\tfrac14,\tfrac14)=\tfrac14-\tfrac1{16}=\tfrac3{16},\quad
K(\tfrac12,\tfrac12)=\tfrac12-\tfrac14=\tfrac14,\quad
K(\tfrac34,\tfrac34)=\tfrac34-\tfrac9{16}=\tfrac3{16}.
\]
Then the off-diagonal entries:
\[
K(\tfrac14,\tfrac12)=\tfrac14-\tfrac18=\tfrac18,\quad
K(\tfrac14,\tfrac34)=\tfrac14-\tfrac3{16}=\tfrac1{16},\quad
K(\tfrac12,\tfrac34)=\tfrac12-\tfrac38=\tfrac18.
\]

**Answer.** \[
\Sigma=\begin{pmatrix}3/16&1/8&1/16\\1/8&1/4&1/8\\1/16&1/8&3/16\end{pmatrix}
=\frac1{16}\begin{pmatrix}3&2&1\\2&4&2\\1&2&3\end{pmatrix}.
\]

**Check.** The matrix is symmetric and its diagonal matches the computed variances. The endpoint \(t=1\) has \(K(1,1)=1-1=0\), consistent with \(X_1=B_1-B_1=0\). The row sums of the scaled matrix are \(6,8,6\), so \((1,1,1)\) is not in the kernel and the variances are not all degenerate.

### Common mistake

Symmetry and a positive diagonal do not make a function a covariance. \(K(1,1)=K(2,2)=1\) with \(K(1,2)=2\) gives the matrix \(\begin{pmatrix}1&2\\2&1\end{pmatrix}\), whose eigenvalues are \(3\) and \(-1\); it is not positive semidefinite and no Gaussian vector has it. Covariances obey \(|K(s,t)|\le\sqrt{K(s,s)K(t,t)}\).
