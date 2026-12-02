# The Markov equation

The Markov equation x squared plus y squared plus z squared equals three x y z has infinitely many positive integer solutions. Its solutions form a tree.

## The equation

Every solution has positive entries, and the smallest is one, one, one. From any solution, fixing two entries and solving for the third gives a quadratic with two roots.

## Vieta jumping

The two roots sum to three times the product of the fixed entries. One root is the known entry, so the other is an integer, which produces a neighbouring solution.

## The tree

Starting from one, one, one and replacing one coordinate at a time generates every solution exactly once. The Markov numbers are the entries that appear.

To check your understanding, check the base triple, sum the roots and start at one one one.

Markov solutions are connected by Vieta jumping, and the jump is an involution that turns one solution into its neighbour.

Each section above supplies the reasoning for one practice family, so work a numeric instance of each before moving on. Write the first step of every instance down before you compute the final value, because the grader checks the number but the method is what the next concept assumes. If an instance refuses to settle, redraw it with smaller coefficients and check the sign of every term; the arithmetic in these families is exact, so a mismatch means a sign or an order of operations, not an approximation.

## Theorem (the Markov tree)

Every positive integer solution of $x^2+y^2+z^2=3xyz$ with $x\le y\le z$ arises from $(1,1,1)$ by repeatedly replacing the largest entry $z$ by $z'=3xy-z$.

## Proof

Fixing $x,y$, the equation is a quadratic in $z$ with roots $z$ and $z'=3xy-z$, so $zz'=x^2+y^2$ and $z'=3xy-z>0$; moreover $z'<z$ whenever $z$ is the largest entry, because $3xy-z<z$ is equivalent to $z^2>x^2+y^2$, which holds for the largest entry unless $(1,1,1)$. So the descent strictly decreases the sum, and it cannot leave the positive integers, hence it reaches a solution with smallest entry 1, then $(1,1,1)$. Reversing gives the construction.

## Worked example

Start at $(1,1,1)$: $1+1+1=3=3\cdot1\cdot1\cdot1$. Replace the largest entry by $3\cdot1\cdot1-1=2$, giving $(1,1,2)$: $1+1+4=6=3\cdot2$. Then $(1,2,5)$: $1+4+25=30=3\cdot10$. Then $(1,5,13)$: $1+25+169=195=3\cdot65$. Then $(1,13,34)$: $1+169+1156=1326$ and $3\cdot1\cdot13\cdot34=1326$.

**Check.** $(1,5,13)$: $1+25+169=195$ and $3\cdot1\cdot5\cdot13=195$, and the descent from 13 gives $3\cdot5-13=2$, recovering $(1,2,5)$.

### Common mistake

Assuming any symmetric-looking triple works. $(3,3,3)$ fails the equation, and the descent only applies to genuine solutions with distinct ordered entries.
