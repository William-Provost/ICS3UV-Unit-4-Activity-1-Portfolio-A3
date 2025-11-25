/**
 * @author William Provost
 * @version 1.0.0
 * @date 2025-11-24
 * @fileoverview This program prints all integers between a start and end value, validating that the end is larger.
 */

// variables
let startValue1: number = 0;
let endValue1: number = 0;

// get start value
startValue1 = parseInt(prompt("Enter Start Value: ") || "0");

// get end value
endValue1 = parseInt(prompt("Enter End Value: ") || "0");

// validate end value is greater than start value
while (endValue1 <= startValue1) {
  endValue1 = parseInt(
    prompt("Sorry, your ending value must be larger than your starting value. Enter another ending value: ") || "0"
  );
}

// print integers from start to end inclusive
for (let i = startValue1; i <= endValue1; i++) {
  console.log(i);
}

console.log("\nDone.");
