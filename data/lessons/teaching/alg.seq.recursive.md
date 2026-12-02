# Recursively Defined Sequences

## Recursive Rules

A recursively defined sequence gives one or more starting values and a rule that produces each later term from earlier ones. For example, a1 = 3 and a(n+1) = a(n) + 4 defines an arithmetic sequence by repeated addition. The rule is not a formula for the nth term directly; it is a procedure, and generating terms means applying it in order. Writing the first several terms is the fastest way to see the pattern.

## Arithmetic and Geometric Recursion

When each term is the previous term plus a constant, the sequence is arithmetic and the constant is the common difference. When each term is the previous term multiplied by a constant, the sequence is geometric and the constant is the common ratio. Recursion can also combine terms, as in the Fibonacci rule a(n+2) = a(n+1) + a(n), which is neither arithmetic nor geometric. Recognising the type tells you which closed form to look for.

## Closed Forms

A closed form expresses a(n) directly in terms of n. For arithmetic recursion it is a1 + (n - 1)d, and for geometric recursion it is a1 r^(n-1). Substituting n gives a later term without listing every earlier one, which is the main reason to convert. For other recurrences, computing several terms and guessing a pattern is a reasonable start, but the guess should be checked against the rule before it is used.

## Theorem (recursive definitions)

A sequence defined by a first term and a recurrence $a_{n+1}=f(a_n)$ is determined uniquely; an arithmetic recursion $a_{n+1}=a_n+d$ has closed form $a_n=a_1+(n-1)d$, and a geometric recursion $a_{n+1}=ra_n$ has $a_n=a_1r^{n-1}$.

## Proof

Induction on $n$: the first term is given, and if $a_n$ is determined then $a_{n+1}=f(a_n)$ is determined, so every term exists and is unique. Iterating the arithmetic recursion adds $d$ exactly $n-1$ times, and iterating the geometric one multiplies by $r$ exactly $n-1$ times.

## Worked example

For $a_1=3$, $a_{n+1}=2a_n-1$, find $a_4$ and a closed form for this recursion.

**Step 1.** $a_2=5$, $a_3=9$, $a_4=17$.

**Step 2.** The pattern is $a_n=2^n+1$: at $n=1$, $3$; at $n=4$, $17$.

**Step 3.** Verify the recurrence: $2(2^n+1)-1=2^{n+1}+1$.

**Answer.** $a_4=17$ and $a_n=2^n+1$.

**Check.** $a_3=9$ and $2(9)-1=17=a_4$.

### Common mistake

Assuming every recursion is arithmetic or geometric; a general $f$ needs its own closed form or none exists.
