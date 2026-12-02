# Zero-sum games

In a zero-sum game one player's gain is the other's loss. A mixed strategy is a probability vector, the payoff is bilinear in the two strategies, and the equilibrium is a saddle point of that bilinear form.

## The payoff matrix

The row player chooses a distribution over rows and the column player a distribution over columns. The expected payoff is the bilinear product of the two distributions with the payoff matrix. A pure strategy is the special case where one coordinate is one.

## The linear program

Computing an equilibrium is a linear program: maximise a scalar value subject to the payoff against every pure column being at least that value. The dual program is the column player's problem, and strong duality makes the two values equal.

## Randomisation as a guarantee

A mixed strategy bounds the opponent's payoff regardless of what the opponent does. That guarantee is the reason randomisation appears in security and in repeated play, where a predictable pure choice is exploitable.

To check your understanding, write the bilinear expectation, maximise the floor value and bound the opponent payoff.

A zero-sum game is a linear program in disguise, and the equilibrium value is a guarantee against any opposing strategy.

## Worked example

The row player chooses rows, the column player chooses columns, and the payoff matrix is
\[
A = \begin{pmatrix} 3 & -1 \\ -2 & 4 \end{pmatrix}.
\]

**Step 1.** Suppose the row player mixes with probability \(p\) on row 1. The payoff against column 1 is \(3p - 2(1-p) = 5p - 2\), and against column 2 it is \(-p + 4(1-p) = 4 - 5p\).

**Step 2.** The row player maximises the worst case, so set the two equal: \(5p - 2 = 4 - 5p\), giving \(p = 0.6\) and value \(1\).

**Step 3.** Let the column player mix with probability \(q\) on column 1. Row 1 pays \(3q - (1-q) = 4q - 1\), and row 2 pays \(-2q + 4(1-q) = 4 - 6q\). Equating gives \(q = 0.5\) and value \(1\).

**Answer.** Value \(1\), with row mix \((0.6, 0.4)\) and column mix \((0.5, 0.5)\).

**Check.** Against the row mix, column 1 gives \(1\) and column 2 gives \(1\); against the column mix, row 1 gives \(1\) and row 2 gives \(1\). Neither player can improve by deviating alone.

## Theorem

Every finite two-person zero-sum game has a value \(v\) such that
\[
v = \max_{p \in \Delta_m} \min_{q \in \Delta_n} p^\top A q = \min_{q \in \Delta_n} \max_{p \in \Delta_m} p^\top A q ,
\]
and the pair achieving it is in equilibrium.

## Derivation

The row player's problem is \(\max v\) subject to \(v \le \sum_i p_i A_{ij}\) for every column \(j\) and \(p \in \Delta_m\). That is a linear program. The column player's problem is its dual, \(\min w\) subject to \(w \ge \sum_j A_{ij} q_j\) for every row \(i\) and \(q \in \Delta_n\). LP duality gives equal optimal values, which is the minimax theorem for this finite case. The equality of the two optima is the whole content: it says that committing to a mixed strategy in advance is as good as seeing the opponent's choice, which is false for general-sum games.

### Common mistake

Looking for a pure-strategy equilibrium. Many zero-sum games, including this one, have none: row 1 beats column 1, column 2 beats row 1, row 2 beats column 2, column 1 beats row 2. Randomising is what produces a stable value.
