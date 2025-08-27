function factorial(n: number): number {
  if (n === 0) {
    return 1;
  }
  let result = 1;
  for (let i = 1; i <= n; i++) {
    result *= i;
  }
  return result;
}

function hitungFactorial(n: number): number {
  const factorialN = factorial(n);
  const pembagi = Math.pow(2, n);
  return Math.ceil(factorialN / pembagi);
}
