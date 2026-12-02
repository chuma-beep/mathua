# Standard Young tableaux

Standard Young tableaux belongs to discrete_math.combinatorics. This lesson separates the idea into three question families: shape or standard tableau, hook length and count tableaux. Each section names the object, shows the computation and states how to check the result.

## Shape or standard tableau

The first family asks for shape or standard tableau. Start by writing the definition, recurrence or condition that connects the given data to the requested integer. Substitute the values and reduce the expression step by step. A useful check is to vary one input and confirm that the answer changes in the direction the definition predicts.

## Hook length

The second family asks for hook length. Use the same object from a different angle: reverse the relation, count the admissible choices or compare two candidate answers. Keep the assumptions visible, because a condition that is easy to overlook is often the whole content of the question. State the resulting integer and explain why the alternative would fail.

## Count tableaux

The third family asks for count tableaux. This is the interpretation or synthesis step. Connect the calculation to the original definition, check the range or sign of the result and say what the answer means for the problem. If a second method is available, compare the two results before moving on.

The three sections form one progression. The first fixes the definition, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so a learner who can move through all three has understood standard young tableaux, not just memorised a formula.

## Theorem (hook-length formula)

Let $\lambda$ be a partition of $n$ drawn as a Young diagram. Then the number of standard Young tableaux of shape $\lambda$, written $f^\lambda$, is
$$f^\lambda=\frac{n!}{\prod_{c\in\lambda}h(c)},$$
where the hook length $h(c)$ counts the cell $c$, the cells to its right in its row and the cells below it in its column.

## Proof

Fill the diagram by repeatedly placing the largest number $n$ into a corner cell, that is a cell with no cell to its right or below. A corner cell $c$ has hook length 1, and removing it leaves a diagram $\lambda^-$ of size $n-1$; conversely every tableau of shape $\lambda^-$ extends uniquely by putting $n$ in $c$. Summing over corners gives $f^\lambda=\sum_{c}f^{\lambda^-_c}$. The claimed formula satisfies the same recursion, because the hook product of $\lambda$ equals $n$ times the hook product of the diagram obtained by deleting a corner, and the hook lengths of the remaining cells are unchanged except for the cells in the same row or column as $c$, whose hooks shrink by exactly one. Hence the two sides agree by induction on $n$.

## Worked example

Count the standard Young tableaux of shape $\lambda=(3,2)$, so $n=5$.

**Step 1.** Draw the hooks. Top row: cell $(1,1)$ has hook length $4$ (two to the right plus one below), $(1,2)$ has $3$, $(1,3)$ has $1$.

**Step 2.** Bottom row: $(2,1)$ has $2$ (one below? no—one to the right), $(2,2)$ has $1$.

**Step 3.** The hook product is $4\cdot3\cdot1\cdot2\cdot1=24$.

**Answer.** $f^{(3,2)}=5!/24=120/24=5$ tableaux.

**Check.** The five tableaux are listed by choosing which two of the five numbers go in the bottom row, subject to the row and column constraints, and the count agrees with the Catalan number $C_3=5$ that counts two-row tableaux of shape $(n-1,n-2)$.

### Common mistake

Using the product of the row lengths instead of the hook lengths overcounts. A second error is drawing the diagram with the columns before the rows, which changes which cells are corners and breaks the recursion even though the shape is transposed.
