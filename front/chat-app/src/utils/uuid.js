export function uuid(len = 8, radix = 16) {
    const chars = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz'.split('');
    const uuid = [];
    radix = radix || chars.length;

    for (let i = 0; i < len; i++) {
        uuid[i] = chars[0 | (Math.random() * radix)];
    }
    return uuid.join('');
}
