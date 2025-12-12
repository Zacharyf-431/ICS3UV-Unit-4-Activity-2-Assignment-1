/**
 * @author: Zachary Fowler
 * @version: 1.0.0
 * @date: 2025-12-9
 * @fileoverview: This file calculates the sum of integers inside and outside a given range
 */


// assign variables 
let insideSum: number = 0;
let outsideSum: number = 0;
let numInputs: number;

// INPUT
// first and second number 
const firstNum: number = Number(prompt("Enter an integer for the start of the range: "));
const secondNum: number = Number(prompt("Enter an integer for the end of the range: "));

// prompt for integers 
do {
  numInputs = Number(prompt("Enter an integer or 0 to end: "));
  // adding the values 
  if (numInputs !== 0) {
    if (numInputs >= firstNum && numInputs <= secondNum) {
      insideSum += numInputs;
    } else {
      outsideSum += numInputs;
    }
  }

} while (numInputs !== 0);

// OUTPUT
console.log(`The sum of integers inside the range is ${insideSum}`);
console.log(`The sum of integers outside the range is ${outsideSum}`);

console.log("\nDone.");