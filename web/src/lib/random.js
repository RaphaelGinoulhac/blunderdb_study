/** @returns a new array holding the same items in random order */
export function shuffled(items) {
    const result = [...items];
    for (let i = result.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [result[i], result[j]] = [result[j], result[i]];
    }
    return result;
}

/** A random index other than `current`, among the questions not done yet, or among all once they all are. */
export function randomIndex(ids, answers, current = -1) {
    const others = [...ids.keys()].filter((i) => i !== current);
    if (others.length === 0) return current;
    const notDone = others.filter((i) => !answers.has(ids[i]));
    const pool = notDone.length > 0 ? notDone : others;
    return pool[Math.floor(Math.random() * pool.length)];
}
