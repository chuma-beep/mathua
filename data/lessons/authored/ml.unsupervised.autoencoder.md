# Autoencoders

Autoencoders studies an autoencoder learns a compressed representation by reconstructing its input. The lesson separates the setup, the computation and the interpretation so practice can test each move.

## The bottleneck

The bottleneck starts from the defining objects. Identify what is given, state the governing relation and check the hypotheses before substituting numbers.

## Parameters

Parameters carries out the computation. Work with explicit small data, simplify exactly and keep the signs and dimensions consistent.

## Reconstruction loss

Reconstruction loss interprets the result and checks it against the definition. Compare with a second example and state what the answer means in autoencoders.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

A complete answer names the relation, substitutes the data and states the result in the language of the problem. When a second method is available, compare the two results before moving on.

## Theorem (a linear autoencoder spans the same subspace as PCA)

An autoencoder minimises $\|x-D(E(x))\|^2$ over an encoder $E$ and decoder $D$; when both are linear with a bottleneck of dimension $k$, the optimal reconstruction projects onto the top $k$ principal subspace, though the individual coordinates need not match the principal components.

## Proof

For linear maps the objective is $\|x-DEx\|^2$, minimised over all rank-$k$ factorisations of the identity approximation. The Eckart-Young theorem says the best rank-$k$ approximation of the data matrix in Frobenius norm is the truncated SVD, so the composite $DE$ is the projection onto the top $k$ singular subspace. Any invertible linear map within that subspace gives an equally good autoencoder, which is why the coordinates are not identified.

## Worked example

**Step 1.** Data with covariance eigenvalues $4,1,0.5$, bottleneck 1.
**Step 2.** The optimal reconstruction error is $1.5$, the sum of the discarded eigenvalues.
**Step 3.** PCA with one component has exactly the same error.

**Answer.** reconstruction error $1.5$, equal to PCA's.

**Check.** The equality is forced by Eckart-Young; the two methods differ only in whether the latent coordinate is the principal direction or a rotation of it.

### Common mistake

adding nonlinearities and still expecting the latent space to be interpretable like PCA; the nonlinear map has no orthogonality guarantee.
