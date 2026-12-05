void main(){
  var person1 = Person('Fahira natasya Anshar', 18);
  person1.greet();
}
class Person {
  String name;
  int age;
  
  Person(this.name, this.age);

  void greet() {
    print('Halo, nama saya $name, usia $age tahun.');
  }
}
