# Recurrence and Return Times

This lesson develops the definition, the main calculation and the interpretation of the idea.

## Returning to a state

A state is recurrent when a chain that starts there returns with probability one. It is transient when the return probability is less than one. Recurrence is a property of the whole chain, not of a single path, so it is computed from the transition structure.

For an irreducible finite chain, every state is recurrent. Infinite chains can have transient states even when every state communicates with every other, as the simple random walk on the integers shows.

The first return time is the number of steps until the chain comes back. Its expectation is finite for a positive recurrent state and infinite for a null recurrent state.

## Stationary probabilities and return times

For an irreducible positive recurrent chain with stationary distribution $\pi$, the expected return time to state $i$ is

$$m_i=\frac{1}{\pi_i}.$$

This is a mean over returns, not a guarantee about the next return. A state with stationary probability one quarter is visited, on average, once every four steps.

The identity connects the long-run fraction of time spent in a state with the waiting time between visits. It is the reason a stationary distribution can be estimated by counting visits in a long simulation.

## Recurrence in practice

To decide recurrence from a transition matrix, look at the return probabilities and their sum. A state is recurrent exactly when the expected number of visits is infinite.

For the simple symmetric random walk on the integers, the return probability is one, but the expected return time is infinite. The walk returns eventually, yet the average wait is unbounded. That distinction separates recurrence from positive recurrence and matters when a model is used to predict waiting times.

## Theorem (recurrence and Kac return times)

An irreducible Markov chain on a finite state space is positive recurrent, and its stationary distribution \(\pi\) satisfies
\[
E_i\left[T_i^{+}\right]=\frac{1}{\pi_i},
\]
where \(T_i^{+}\) is the first return time to state \(i\).

## Proof

Split the path into successive visits to state \(i\). The times between visits are independent and identically distributed by the strong Markov property, so visits form a renewal process. Over a long horizon of \(N\) steps the expected number of visits to \(i\) is \(N\pi_i\) by the ergodic theorem, while each renewal cycle has mean length \(E_i[T_i^{+}]\). The ratio of visits to steps is therefore
\[
\frac{1}{E_i[T_i^{+}]}=\pi_i,
\]
which gives the formula. A finite irreducible chain has a unique stationary distribution with \(\pi_i>0\) for every \(i\), so every return time is finite.

## Worked example

A two-state chain has
\[
P=\begin{pmatrix}0.9&0.1\\0.5&0.5\end{pmatrix}.
\]
Find the stationary distribution and the expected return times to each state.

Stationarity requires \(\pi P=\pi\). The first coordinate gives
\[
\pi_1=0.9\pi_1+0.5\pi_2
\quad\Longrightarrow\quad
0.1\pi_1=0.5\pi_2
\quad\Longrightarrow\quad
\pi_1=5\pi_2.
\]
With \(\pi_1+\pi_2=1\),
\[
\pi=\left(\tfrac56,\tfrac16\right).
\]
Kac's formula then gives
\[
E_1[T_1^{+}]=\frac{1}{5/6}=1.2,\qquad
E_2[T_2^{+}]=\frac{1}{1/6}=6.
\]

**Answer.** \(\pi=(5/6,1/6)\), with expected return times \(1.2\) steps to state 1 and \(6\) steps to state 2.

**Check.** The weighted sum of return times is
\[
\tfrac56(1.2)+\tfrac16(6)=1+1=2,
\]
the number of states, which is the general identity \(\sum_i\pi_iE_i[T_i^{+}]=|S|\). State 1 has a large self-loop and a short return time; state 2 is visited rarely and takes long to return.

### Common mistake

A large self-transition probability does not by itself imply a long return time. State 1 has probability \(0.9\) of staying put, yet it returns in \(1.2\) steps on average, because it is also the state the chain occupies most of the time. The return time is governed by the stationary mass \(1/\pi_i\), not by the diagonal entry alone.
