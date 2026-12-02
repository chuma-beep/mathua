## Counting outcomes

Many probability questions reduce to counting. If a sample space has equally likely outcomes, the probability of an event is the number of outcomes in the event divided by the number of outcomes in the space, so an error in the count is an error in the probability. The multiplication principle counts sequences of choices: if one stage has $m$ options and the next has $n$ for each of them, the pair has $mn$. The addition principle counts alternatives within one choice, and it applies only when the alternatives do not overlap. The common mistake is to add counts that belong to consecutive stages, or to multiply counts that describe two ways of splitting the same set into cases.

## Worked example

A access code consists of two letters followed by three digits, with repetition allowed. There are $26$ choices for each letter and $10$ for each digit, so the multiplication principle gives

$$26 \cdot 26 \cdot 10 \cdot 10 \cdot 10 = 676{,}000$$

codes. If the three digits must be distinct, the digit part becomes $10 \cdot 9 \cdot 8 = 720$, and the count drops to $676 \cdot 720 = 486{,}720$.

A second case: from eight people, choose a chair, a secretary and a treasurer, with no one holding two offices. The chair has $8$ choices, the secretary $7$ and the treasurer $6$, so there are $8 \cdot 7 \cdot 6 = 336$ assignments. Order matters here because the offices differ.

## Derivation

The multiplication principle: if a first choice can be made in $m_1$ ways and, for each of those, a second in $m_2$ ways, the pair can be made in $m_1 m_2$ ways. Induction extends this to any finite number of stages, so a sequence of independent choices has count equal to the product of the stage counts.

The addition principle: if the possible cases are disjoint, the total count is the sum of the case counts. When cases overlap, the sum double-counts the overlap, and inclusion-exclusion corrects it:

$$|A \cup B| = |A| + |B| - |A \cap B|.$$

The two principles answer different questions. Multiplication counts sequences of choices; addition counts alternatives within one choice. Most counting errors come from using one where the other belongs: adding the choices at two stages, or multiplying two ways of splitting into cases.

Permutations and combinations are the two principles applied in order. Arrangements of $k$ from $n$ are the falling product $n(n-1)\cdots(n-k+1)$; subsets divide that product by $k!$ because each subset was counted once per ordering of its elements.

## Practice

1. A password is four digits, repetition allowed. How many passwords are possible?
2. From six runners, in how many ways can first, second and third place be filled?

Answers: (1) $10^4 = 10{,}000$. (2) $6 \cdot 5 \cdot 4 = 120$.
