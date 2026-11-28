const arr = [15,20, 10]
for(let i = 0; i < arr.length; i++){
    arr[i] = arr[i] * 2;
}
console.log(arr);

Array.prototype.myMap = function(callback) {
    if(typeof callback !== "function"){
        throw new Error("Pleas pass function")
    }

    const modifiedResult = []

    for(let i = 0; i < this.length; i++){
        modifiedResult[i] = callback(this[i], i)
    }

    return modifiedResult;
}

const newArray = arr.myMap((value, index) => {
    if(index === 1){
        return value * 10
    } else {
        return value + 25
    }
})

console.log(newArray);

const name = "नमस्ते";

for (const char of name) {
    console.log(char);
}

const user = {
    name: "Kamala Ghimire"
}
console.log(user)


const student = user
student.name = "Karun Ghimire"
console.log(user)
console.log(student)