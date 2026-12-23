/** @returns a new array holding the same items in random order */
export function shuffled(items) {
    const result = [...items];
    for (let i = result.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [result[i], result[j]] = [result[j], result[i]];
    }
    return result;
}

export function startSession(questionIds) {
    return { queue: shuffled(questionIds), total: questionIds.length, missed: [] };
}

/** Removes the current question. A miss goes back to the end of the queue. */
export function answer(session, correct) {
    const [id, ...rest] = session.queue;
    if (correct) return { ...session, queue: rest };
    return { ...session, queue: [...rest, id], missed: [...new Set([...session.missed, id])] };
}

/** A random index in 0..length-1 other than `index`, so that "Random" always moves. */
export function randomOtherIndex(index, length) {
    if (length < 2) return index;
    return (index + 1 + Math.floor(Math.random() * (length - 1))) % length;
}
