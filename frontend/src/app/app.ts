import { Component } from '@angular/core';
import { SummarizerComponent } from './components/summarizer/summarizer.component';

@Component({
  selector: 'app-root',
  imports: [SummarizerComponent],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App {}
