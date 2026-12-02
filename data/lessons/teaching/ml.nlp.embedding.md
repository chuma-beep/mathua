# Word embeddings

## Distributed representations

A word embedding maps each token to a dense vector so that similar words have nearby vectors. The vectors are learned from co-occurrence statistics or as part of training a larger language model.

A vocabulary of V tokens with embedding dimension d requires a table of V times d numbers. The table is usually much smaller than a one-hot representation of the same vocabulary.

## Context windows

Skip-gram training predicts context words from a centre word. With window size w, each token is paired with up to w tokens on either side, so a sequence of n tokens yields about 2 times w times n training pairs before edge effects.

Negative sampling replaces the full softmax over the vocabulary with a small set of positive and negative pairs, which makes training practical for large vocabularies.

## Using embeddings

Cosine similarity compares the directions of two vectors and ignores their lengths. It is computed as the dot product divided by the product of the norms.

When two pretrained embedding spaces are concatenated, the resulting dimension is the sum of the two dimensions. Downstream layers must be sized for that combined width.

## Theorem (embeddings place similar words close in a vector space)

A word embedding maps each token to a dense vector trained so that co-occurrence statistics are preserved; the similarity between two words is measured by the cosine $\frac{u\cdot v}{\|u\|\|v\|}$, and the training objective of skip-gram maximises $\sum\log\sigma(u_o\cdot v_c)+\sum_j\log\sigma(-u_j\cdot v_c)$ over context and negative samples.

## Proof

The skip-gram objective makes the dot product of a word and its observed context large and the dot product with random negative samples small. At the optimum, $\sigma(u\cdot v)$ approximates the probability that the pair co-occurs, so $u\cdot v$ approximates the pointwise mutual information up to a constant, which is why the geometry reflects meaning.

## Worked example

**Step 1.** Vectors $u=(1,2)$, $v=(2,1)$, $w=(-1,0)$.
**Step 2.** $\cos(u,v)=4/5=0.8$; $\cos(u,w)=-1/\sqrt5=-0.447$.
**Step 3.** The first pair is similar, the second opposed.

**Answer.** cosine $0.8$ and $-0.447$.

**Check.** The norms are $\sqrt5$ each, so the normalisation matters: without it the dot products would be 4 and $-1$, a different ranking only by accident.

### Common mistake

comparing raw dot products across words of different frequencies; frequent words have larger norms and appear more similar to everything.
