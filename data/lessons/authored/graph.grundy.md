# The Grundy number

The Grundy number is the most colours a greedy colouring can be forced to use.

## Greedy colouring

A greedy colouring visits the vertices in a fixed order and gives each vertex the smallest colour not used by an earlier neighbour. Different orders can produce different numbers of colours.

## The definition

The Grundy number \(\Gamma(G)\) is the maximum number of colours over all vertex orders. Every colour class is nonempty, and colour \(i\) is used only when a neighbour already carries every colour below \(i\).

## Values

The complete graph \(K_n\) has \(\Gamma=n\) for every order. A path on at least two vertices has \(\Gamma=2\), and a complete bipartite graph has \(\Gamma=2\). Deleting one edge from \(K_n\) lowers the Grundy number to \(n-1\).

To check your understanding, order the vertices, maximise over orders and colour a complete graph.

The Grundy number measures how badly a greedy colouring can behave, not how many colours the graph needs.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Grundy number of a greedy colouring)

The Grundy number $\Gamma(G)$ is the largest number of colours a greedy colouring can use, over all vertex orders. It satisfies $\chi(G)\le\Gamma(G)\le\Delta(G)+1$.

## Proof

A greedy colouring is proper, so it uses at least $\chi$ colours and $\Gamma\ge\chi$. When a vertex receives colour $t$, it has a neighbour of each colour $1,\dots,t-1$ at the moment it is coloured, so $t-1\le\deg(v)\le\Delta$ and no vertex ever receives colour $\Delta+2$; hence $\Gamma\le\Delta+1$.

## Worked example

Compute $\Gamma(C_5)$.

**Step 1.** Order the vertices so that each new vertex sees colours 1 and 2: start with $v_1$, colour 1.

**Step 2.** A neighbour of $v_1$ takes colour 2.

**Step 3.** The next vertex adjacent to both takes colour 3, and the remaining two can then be coloured with 1 and 2, so a greedy order reaches 3 colours.

**Answer.** $\Gamma(C_5)=3=\chi(C_5)=\Delta+1$.

**Check.** No vertex has degree above 2, so no colour above 3 can appear, matching the upper bound $\Delta+1=3$.

### Common mistake

Assuming greedy colouring always uses $\chi$ colours; a bad order can waste colours, and the Grundy number measures the worst case.
