# Huffman coding

Huffman coding builds an optimal prefix code by repeatedly merging the two least frequent symbols. The merged node's frequency is their sum, and the final tree is read as binary code words.

## The greedy merge

Start with one leaf per symbol weighted by frequency. Merge the two smallest weights, insert the parent, and repeat until one root remains.

## Prefix codes

Leaves carry symbols, so no code word is a prefix of another. A stream can therefore be decoded without separators.

## Optimality

An exchange argument shows that the two least frequent symbols may be placed at maximum depth, which justifies each greedy merge.

To check your understanding, take two smallest weights, place symbols at leaves and exchange the deepest pair.

Huffman's tree is optimal among prefix codes for the given frequencies. The algorithm is a clean example of a greedy choice proved by exchange.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (Huffman coding is optimal among prefix codes)

Repeatedly merging the two least probable symbols into a new symbol whose probability is their sum produces a binary prefix code with minimum expected codeword length.

## Proof

Let $x,y$ be the two least probable symbols, with probabilities $p_x\le p_y$, and let $T$ be an optimal tree. Swapping labels so that $x$ and $y$ are siblings at maximum depth does not increase the expected length, because the smallest probabilities should occupy the deepest leaves (exchange argument on the products $p_i\ell_i$). Contracting that sibling pair into one leaf of probability $p_x+p_y$ turns $T$ into a tree $T'$ for the reduced alphabet with $L(T)=L(T')+p_x+p_y$. Induction on the alphabet size now gives that the greedy merge, which realises the minimum possible increment $p_x+p_y$, yields an optimal tree at every stage.

## Worked example

Probabilities $0.4,0.2,0.2,0.1,0.1$.

**Step 1.** Merge $0.1+0.1=0.2$. Set is $0.4,0.2,0.2,0.2$.

**Step 2.** Merge two $0.2$s: $0.4$. Set is $0.4,0.4,0.2$.

**Step 3.** Merge $0.2+0.4=0.6$. Set is $0.4,0.6$.

**Step 4.** Merge $0.4+0.6=1.0$.

**Answer.** Reading depths from the tree: lengths $1,2,3,4,4$ for the probabilities in decreasing order, so the expected length is $0.4(1)+0.2(2)+0.2(3)+0.1(4)+0.1(4)=0.4+0.4+0.6+0.4+0.4=2.2$ bits.

**Check.** The entropy is $-\sum p\log_2 p\approx0.4(1.322)+0.4(2.322)+0.2(3.322)=0.529+0.929+0.664=2.122$ bits, and $2.122\le2.2\le2.122+1$ is exactly Shannon's bound $H\le L<H+1$.

### Common mistake

Merging the two most probable symbols builds a valid tree with a long expected length; the greedy step is the opposite one. A second mistake is forgetting that the code must be a prefix code, so a codeword that is a prefix of another cannot be decoded on the fly.
