const mongoos = require('mongoose');
const Schema = mongoose.Schema;

const apparitionSchema = new Schema({
  title: String,
  story: String,
  date: String,
  location: String,
});

module.exports = mongoose.model('Apparition', apparitionSchema);