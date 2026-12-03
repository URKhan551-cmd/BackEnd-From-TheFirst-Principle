// Controller / Handlers  the HTTP boundary
// convert the HTTP communication into application operations.
// think like  an adapter between app and out world 

// suppose a client sends 
GET /api/books/42
// Extarct 42 from URL
// validate the identifier.
// obtain authentication user identity 
// call the appropriate service function 
// receivve results / response 
// conveert the result / res to HTTP response properly  
// THE CONTROLLER should not need to knwo how thw DB stores the books detaiils 

// Node + Express
const bookService = require("../services/bookService");  // example
async function getBook(req, res, next){
    try {
        const bookId = Number(req.params.id);   // params.id extract the path Parameter
        if(!Number.isInteger(bookId) || bookId <= 0){  // chcek is it Number or string
            return res.status(400).json({
                error: "Inavlid book ID",
            });
        }

        const book = await bookService.getBookById(bookId);  // delegates application work

        if(!book){
            return res.status(400).json({
                error: "Book not found",
            });
        }

        return res.status(200).json({
            data: book,   // serialize the result into HTTP response
        });

    } catch (error) {
        next(error);  // transfer the errror to express error handling pipeline.
    }
}

// why next(error)   because controller should not need to independently implement the entire error response mechanism

module.exports = {
    getBook
};