# Boolean Functions

## From Truth Tables to Functions

A Boolean function takes n input bits and returns one output bit. Its behaviour is completely described by a truth table with 2 to the power n rows, one for each assignment of the inputs.

Two functions are equal when they agree on every row. A formula is only a description of a function; different formulas can describe the same function.

The number of possible functions grows very quickly with n, which is why Boolean functions are usually described by formulas or by a list of the rows where the output is one.

## Minterms and Normal Forms

Each row where the output is one contributes a minterm, a conjunction that is true on exactly that assignment. Joining the minterms with OR gives the disjunctive normal form.

The number of minterms is the number of ones in the truth table. A function with no minterms is the constant zero, and a function with every row a minterm is the constant one.

Simplifying a normal form means finding a shorter formula for the same set of rows.

## Counting and Evaluating

Counting the ones in a table is the most direct way to identify a Boolean function. Evaluating a formula at an assignment is the same process in the other direction.

Use the standard precedence NOT, then AND, then OR, and parenthesise anything unusual. A single wrong row is enough to change the function.

These skills support circuits, satisfiability and coding, where the exact set of accepting assignments is the object of interest.

## Theorem (every Boolean function is a disjunction of minterms)

Every Boolean function $f:\{0,1\}^n\to\{0,1\}$ can be written as a disjunction of the minterms on which it takes the value $1$.

## Proof

For each input $a = (a_1,\dots,a_n)$ with $f(a)=1$, define the minterm $m_a = \bigwedge_i \ell_i$ where $\ell_i = p_i$ if $a_i = 1$ and $\ell_i = \neg p_i$ otherwise. Then $m_a(x) = 1$ exactly when $x = a$: any other input disagrees in some coordinate, making the corresponding literal false. Let $f = \bigvee_{a: f(a)=1} m_a$. On an input $x$ with $f(x)=1$ the minterm $m_x$ appears in the disjunction and is true, so the right side is $1$; on an input with $f(x)=0$ every minterm is false there, so the right side is $0$. The two functions agree everywhere. Counting the truth tables gives $2^{2^n}$ distinct functions.

## Worked example

Express exclusive or on two variables in disjunctive normal form.

**Step 1.** Write the truth table: $(0,0)\mapsto 0$, $(0,1)\mapsto 1$, $(1,0)\mapsto 1$, $(1,1)\mapsto 0$.

**Step 2.** Read off the rows with output $1$: $(0,1)$ contributes $\neg p\wedge q$, and $(1,0)$ contributes $p\wedge\neg q$.

**Step 3.** Disjoin: $p\oplus q = (\neg p\wedge q)\vee(p\wedge\neg q)$.

**Answer.** The DNF has two minterms, and for $n=2$ there are $2^{4} = 16$ Boolean functions in total.

**Check.** Evaluate at $(1,1)$: both minterms are false, so the formula gives $0$, matching the table.

### Common mistake

Counting Boolean functions as $2^n$. There are $2^n$ possible inputs but each row of the truth table is chosen independently, so the count is $2^{2^n}$.
