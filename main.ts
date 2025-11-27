/**
 * @author Marko Skorupan
 * @version 1.0.0
 * @date 2025-11-27
 * @fileoverview Sum 5 Numbers.
 */

let amount: number = parseInt(prompt("How many integers will be added: ") || "0");
let sum: number = 0;

for (let counter = 1; counter <= amount; counter++) {
  let value = parseInt(prompt("Enter an integer: ") || "0");
  sum += value;
}

console.log(`The sum is ${sum}`);

console.log("\nDone.");