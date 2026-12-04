const bookRepository = require("../repositories/bookRepository");


async function createBook(input, userId){
    // assuming we do have the kind of func findByTitleAndUser() which takes title and user parameter.
    // this func retrieve some books we have in our account 
    const existingBook = await bookRepository.findByTitleAndUser(input.title, userId);

    if(existingBook){
        const error = new Error("Book already exists.");
        error.code = "BOOK_ALREADY_EXISTS";
        throw error;
    }

    const book = await bookRepository.create({
        title: input.title,
        author: input.author,
        userId,
    });

    return book;
}

async function getBookById(id){
    // assume e do have that fuunc which retrieve a book by its Id
    return bookRepository.findById(id);
}

module.exports = {
    createBook,
    getBookById,
} 

// notice there is no 
// NO req
// NO res
// No HTTP status code
// no Express methdos
// No SQL statements.

// this mean a service can be called by HTTP api
// A background worker can call 
// A schedule job 
// command line application  