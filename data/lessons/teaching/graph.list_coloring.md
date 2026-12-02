# List Coloring

**List coloring:** Each vertex receives a list of allowed colors, and a list coloring chooses one color from each list so that adjacent vertices differ. A graph is $k$-choosable when every assignment of lists of size $k$ admits a list coloring. The list chromatic number $\chi_\ell(G)$ is the smallest such $k$.

## Colors chosen from lists

List coloring is a generalization of ordinary coloring: giving every vertex the same list of $k$ colors recovers a $k$-coloring. The lists can be different, which makes the problem harder. A graph that is $k$-colorable need not be $k$-choosable, so $\chi_\ell(G) \ge \chi(G)$.

## Worked: even and odd cycles

1. An even cycle is 2-choosable: color from one vertex around, avoiding the previous color, and the even length closes consistently.
2. An odd cycle is not 2-choosable; three colors are needed in the worst case.
3. A path is 2-choosable: color from one end, and each next vertex has at most one forbidden color.
4. Complete bipartite graphs can require more colors than their chromatic number, so choosability is genuinely stronger.

## Choosability versus chromatic number

The gap between $\chi$ and $\chi_\ell$ can be arbitrarily large: bipartite graphs can have arbitrarily high list chromatic number. The list version of Brooks' theorem says $\chi_\ell \le \Delta + 1$ for connected graphs that are not complete or odd cycles, matching the ordinary bound. List coloring is the right model when each item has its own set of allowed slots, as in channel assignment.

## Theorem (characterisation of 2-choosable graphs)

A graph is 2-choosable exactly when it is a forest, so $\chi_\ell(G)\le2$ if and only if $G$ has no cycle. For cycles, $\chi_\ell(C_{2m})=2$ and $\chi_\ell(C_{2m+1})=3$.

## Proof

A forest is 2-choosable by the leaf-removal argument. If $G$ contains a cycle, take an even cycle with lists of size 2 on alternate vertices and lists of size 3 on the others; every attempt to colour forces two adjacent vertices to share a colour, so $G$ is not 2-choosable. An odd cycle needs three colours by the same forcing argument, while an even cycle can be coloured alternately from any two-element lists once the pairing is chosen.

## Worked example

Show $C_4$ is 2-choosable on the lists $L_1=\{1,2\}$, $L_2=\{2,3\}$, $L_3=\{1,3\}$, $L_4=\{1,2\}$.

**Step 1.** Set $c_1=1$.

**Step 2.** $c_2=2$ avoids $c_1$ and lies in $L_2$.

**Step 3.** $c_3=3$ avoids $c_2$ and lies in $L_3$.

**Step 4.** $c_4=1$ differs from $c_3=3$ and from $c_1=1$ is not required because vertices 4 and 1 are not adjacent.

**Answer.** The colouring $1,2,3,1$ is proper, so this instance is satisfiable.

**Check.** Both endpoints of every edge differ: $1\ne2$, $2\ne3$, $3\ne1$, and the list membership holds at each vertex.

### Common mistake

Treating list colouring as ordinary colouring with per-vertex relabelling, which ignores that the lists differ globally.
