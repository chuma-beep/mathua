# Stable matching

Stable matching pairs two equal-sized groups using preference lists. The Gale-Shapley algorithm lets one side propose and produces a stable matching.

## Proposals

Each proposer approaches partners in preference order. A free partner accepts. A partner who is already matched compares the new proposal with the current match and keeps the preferred one.

## The stable matching

The algorithm ends with a perfect matching. No unmatched pair would both prefer each other to their current partners. That is the definition of stability.

## Counting proposals

Every approach is a proposal, including the ones that are rejected. The total count measures the work done by the algorithm. It depends on the preference lists, not only on the number of participants.

The three sections are one chain. The first names the object, the second performs the computation and the third reads the result in context. Practice asks one family from each section, so the three moves stay connected.

A complete answer names the relation, substitutes the given values and states the result in the language of the problem. Where a second method is available, compare the two results before moving to the next question.

## Theorem (stable matchings exist)

With $n$ men and $n$ women each ranking all members of the other side, a stable matching, one with no blocking pair who prefer each other to their partners, always exists; the Gale-Shapley proposal algorithm finds one, and it is man-optimal and woman-pessimal.

## Proof

A man proposes to women in order of preference, each woman keeps the best proposal so far and rejects the rest, and rejected men continue. The algorithm terminates because each proposal advances a man$\\'$s position. At termination everyone is matched, since an unmatched man would have proposed to all women and none kept him, forcing some woman to be unmatched while holding a proposal. No blocking pair exists: if a man prefers $w$ to his partner, he proposed to $w$ earlier and was rejected, so $w$ prefers her final partner.

## Worked example

**Step 1.** Two men $m_1,m_2$ and women $w_1,w_2$; both men rank $w_1$ first, both women rank $m_1$ first.
**Step 2.** $m_1$ proposes to $w_1$, kept; $m_2$ proposes to $w_1$, rejected; $m_2$ proposes to $w_2$.
**Step 3.** Matching $m_1w_1$, $m_2w_2$ is stable.

**Answer.** Stable matching $m_1w_1$, $m_2w_2$.

**Check.** The only candidate blocking pair is $m_2w_1$, and $w_1$ prefers $m_1$ to $m_2$, so it is not blocking.

### Common mistake

assuming stability requires equal happiness; the algorithm optimises for the proposing side, and the other side gets its worst stable partner.
