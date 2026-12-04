function getUpperCase(string){
    return string.toUpperCase();
}

function getLowerCase(string){
 return string.toLowerCase();
}

function getSentenceCase(string){
if(!string) return "";   
     return string.charAt(0).toUpperCase() + string.slice(1).toLowerCase(); 
}


function getProperCase(string){
    if(!string) return "";
    return string.toLowerCase().split(" ").map(word => word.charAt(0).toUpperCase() + word.slice(1)).join(" ");
}


module.exports = {
    getUpperCase,
    getLowerCase,
    getSentenceCase,
    getProperCase,
}; 