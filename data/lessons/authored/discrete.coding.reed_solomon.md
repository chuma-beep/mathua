# Reed-Solomon codes

Reed-Solomon codes belongs to discrete_math.coding. This lesson separates the idea into three question families: evaluation codeword, distance and correct errors. Each section names the object, shows the computation and states how to check the result.

## Evaluation codeword

The first family asks for evaluation codeword. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Distance

The second family asks for distance. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Correct errors

The third family asks for correct errors. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood reed-solomon codes, not just memorised a formula.

## Theorem (Reed–Solomon codes are MDS)

Fix distinct points $x_1,\dots,x_n\in\mathbb F_q$ with $n\le q$. The code that maps a polynomial $f$ of degree $<k$ to the word $(f(x_1),\dots,f(x_n))$ is linear of dimension $k$ and has minimum distance $n-k+1$.

## Proof

Linearity is clear, and the map from polynomials of degree $<k$ to codewords is injective because a nonzero polynomial of degree $<k$ has at most $k-1$ roots, so at most $k-1$ of the values $f(x_i)$ vanish and at least $n-k+1$ are nonzero. A difference of two codewords is again a codeword, so the minimum distance equals the minimum weight, which is at least $n-k+1$. The Singleton bound says distance cannot exceed $n-k+1$, so equality holds.

## Worked example

Take $q=7$, $n=6$ with points $1,2,3,4,5,6$, and $k=2$ with $f(x)=3+2x$.

**Step 1.** Evaluate: $f(1)=5$, $f(2)=0$, $f(3)=2$, $f(4)=4$, $f(5)=6$, $f(6)=1$, so the codeword is $(5,0,2,4,6,1)$.

**Step 2.** The distance is $6-2+1=5$, so two errors can be corrected. Suppose the received word is $(5,1,2,4,6,1)$, differing only at position 2.

**Step 3.** Any other codeword would have to agree with the received word in at least four of six positions; but two distinct linear polynomials agree in at most one position, so at least five positions would disagree, contradicting four agreements. The nearest codeword is therefore unique and equals the one sent.

**Answer.** Decoding returns $(5,0,2,4,6,1)$, that is $f(x)=3+2x$, and the single error at position 2 is corrected.

**Check.** The received word $(5,1,2,4,6,1)$ is at distance 1 from the codeword and distance at least 4 from every other codeword, since $d=5$ and the triangle inequality allows one closer word only within distance 2.

### Common mistake

Reed–Solomon decoding is not "average the values"; it is interpolation with error positions as unknowns (Berlekamp–Welch), which is what limits correctable errors to $\lfloor (n-k)/2\rfloor$. Using $n-k$ errors is possible only with list decoding.
