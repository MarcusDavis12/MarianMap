const express = require('express');
const path = require('path');
const mongoos = require('mongoose');
const Apparition = require('./models/apparitions');

mongoose.connect('mongodb://localhost:27017/apparitionsDB', {
  useNewUrlParser: true,
  useCreateIndex: true,
  useUnifiedTopology: true
});

const db = mongoose.connection;
db.on('error', console.error.bind(console, 'connection error:'));
db.once('open', () => {
  console.log('Connected to the database');
});

const app = express();

app.set('view engine', 'ejs');
app.set('views', path.join(__dirname, 'views'));

app.get('/', (req, res) => {
  res.render('home')
});

app.get('/apparitions', async (req, res) => {
  const appar = new Apparition({
    title: 'Our lady of Pontmain',
    story: 'Our Lady of Pontmain, also known as Our Lady of Hope, is the title given to the Virgin Mary following her apparition at Pontmain, France on 17 January 1871.',
    date: '1871-01-17',
    location: 'Pontmain, France'
  });
  await appar.save();
  res.send(appar);
});

app.listen(3000, () => {
  console.log('Server is running on port 3000');
})
