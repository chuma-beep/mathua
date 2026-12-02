# Transformers for NLP

**Transformer for text:** Self-attention over token embeddings plus positional encodings, stacked in layers with multiple heads. Order comes only from the encodings, the attention itself is permutation equivariant.

## Worked: why order needs encoding

Take the sentences "dog bites man" and "man bites dog" with identical token embeddings:
1. Without positional encoding, self-attention sees the same multiset of tokens in both, outputs reorder with inputs, so the two sentences get the same representation up to order.
2. Add sinusoidal encodings: position 1, 2, 3 markers differ, so "dog" as subject versus object enters different queries.
3. The model now separates agent from patient, word order becomes visible to attention.

So encodings carry all sequential information: remove them and the transformer is a bag-of-words model.

## Worked: BERT base dimensions

Take BERT base: 12 layers, hidden width 768, 12 heads:
1. Per-head dimension: $768/12 = 64$, each head attends in a 64-dimensional subspace.
2. One layer's attention matrix on 512 tokens is $512\times 512$: about 262000 weights per head per layer.
3. Twelve heads times 12 layers re-derive relations (syntax, coreference, agreement) in parallel subspaces.

So width splits across heads, depth stacks relations: dimensions budget expressiveness, heads divide the labor.

## When the decoder masks

Generation must not see the future: the decoder applies a causal mask zeroing attention to later positions, making prediction autoregressive. Encoders (BERT-style) skip the mask and read both directions, bidirectional understanding, but no generation.

## Theorem (positional encoding injects order into a permutation-invariant layer)

Self-attention is equivariant to permutation, so order must be added explicitly, for example by $PE_{pos,2i}=\sin(pos/10000^{2i/d})$ and $PE_{pos,2i+1}=\cos(pos/10000^{2i/d})$; the encoding lets the model recover relative offsets because $PE_{pos+k}$ is a linear function of $PE_{pos}$.

## Proof

The attention weights depend only on the content of the queries and keys, so permuting the input permutes the output identically. Adding a position-dependent vector breaks that symmetry. For the sinusoidal form, the pair $(\sin(\omega(pos+k)),\cos(\omega(pos+k)))$ is a rotation of the pair at $pos$ by angle $\omega k$, and a fixed linear map implements that rotation for each frequency, which is why relative positions are linearly recoverable.

## Worked example

**Step 1.** $d=4$, positions 0 and 1.
**Step 2.** $PE_0=(0,1,0,1)$; $PE_1=(\sin1,\cos1,\sin0.01,\cos0.01)=(0.8415,0.5403,0.0100,0.99995)$.
**Step 3.** The high-frequency pair rotates by about a radian per step while the low-frequency pair barely moves.

**Answer.** $PE_1$ differs from $PE_0$ in every coordinate, so the two positions are distinguishable.

**Check.** The encoding is deterministic and unbounded in position, so sequences longer than those seen in training still receive distinct encodings.

### Common mistake

using learned positional embeddings and then extrapolating to longer sequences; the embeddings for unseen positions are untrained.
