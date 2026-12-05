void main() {
  Map<String, int> ages = {
    'Fahira': 48,
    'Rara': 60,
    'Arini': 53,
  };

  var person = {
    'name': 'Fahira',
    'age': 48,
    'isStudent': false,
  };
  
  ages['Fahira'] = 48;
  ages['Rara'] = 60;
  ages.remove('Arini');

  print(ages);
  print(person);
}
