/** 
 * @author Brayden Thistle
 * @version 1.0.0
 * @date 2025-10-07
 * @fileoverview this program solves a few simple equations aswell as calculates the radius of a sphere given the volume
 */

// calculates 17 - 13
console.log((17 - 13));

// calculates 18.75 + 19.21 + 3.68 - 12.99
console.log((18.75 + 19.21 + 3.68 - 12.99));

// calculates 16 + 23 + 85 + 17 + 21
console.log((16 + 23 + 85 + 17 + 21));

//describes the equation im solving
console.log("The volume of a square is 2345.87cm3. What is its radius using the formula R= cube root (3 * V) / (4 * pi)?");

//solves the equation using the formula
console.log("The radius of the sphere is " + (Math.cbrt((3 * 2345.87) / (4 * Math.PI))) + "cm");

console.log("\nDone")