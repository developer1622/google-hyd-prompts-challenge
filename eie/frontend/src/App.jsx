import { useState, useRef } from 'react';

function App() {
  const [isRecording, setIsRecording] = useState(false);
  const [audioUrl, setAudioUrl] = useState(null);
  const [statusText, setStatusText] = useState("Press to Record Emergency");
  
  const mediaRecorderRef = useRef(null);
  const audioChunksRef = useRef([]);

  const handleStartRecording = async () => {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const mediaRecorder = new MediaRecorder(stream);
      mediaRecorderRef.current = mediaRecorder;
      audioChunksRef.current = [];

      mediaRecorder.ondataavailable = (event) => {
        if (event.data.size > 0) {
          audioChunksRef.current.push(event.data);
        }
      };

      mediaRecorder.onstop = () => {
        const audioBlob = new Blob(audioChunksRef.current, { type: 'audio/webm' });
        const url = URL.createObjectURL(audioBlob);
        setAudioUrl(url);
        setStatusText("Recording Saved. Ready to Send.");
        setIsRecording(false);
      };

      mediaRecorder.start();
      setIsRecording(true);
      setStatusText("Recording... Tap again to STOP");
      setAudioUrl(null); // Clear previous if any
    } catch (err) {
      console.error("Error accessing microphone:", err);
      setStatusText("Microphone access denied!");
    }
  };

  const handleStopRecording = () => {
    if (mediaRecorderRef.current && isRecording) {
      mediaRecorderRef.current.stop();
      mediaRecorderRef.current.stream.getTracks().forEach(track => track.stop());
    }
  };

  const toggleRecording = () => {
    if (isRecording) {
      handleStopRecording();
    } else {
      handleStartRecording();
    }
  };

  return (
    <div className="min-h-[100svh] bg-neutral-900 text-white flex flex-col items-center justify-center p-6 space-y-12 w-full">
      <div className="text-center w-full max-w-2xl px-4 flex flex-col items-center">
        <h1 className="text-5xl md:text-7xl font-extrabold text-red-500 uppercase tracking-widest mb-6">
          Emergency
        </h1>
        <p className="text-xl md:text-3xl font-bold bg-yellow-400 text-black inline-block px-6 py-3 rounded-lg shadow-lg">
          {statusText}
        </p>
      </div>

      <button
        onClick={toggleRecording}
        className={`w-64 h-64 md:w-80 md:h-80 rounded-full flex items-center justify-center text-5xl md:text-6xl font-black uppercase transition-all duration-300 shadow-[0_0_60px_rgba(0,0,0,0.5)] border-[12px] active:scale-95 select-none ${
          isRecording 
            ? 'bg-yellow-400 border-yellow-500 text-black animate-pulse shadow-yellow-500/50' 
            : 'bg-red-600 border-red-800 text-white hover:bg-red-500 shadow-red-600/50'
        }`}
        style={{ WebkitTapHighlightColor: 'transparent' }}
      >
        {isRecording ? "Stop" : "Record"}
      </button>

      {audioUrl && !isRecording && (
        <div className="flex flex-col items-center gap-6 w-full max-w-md animate-in slide-in-from-bottom-4 fade-in duration-300">
          <audio src={audioUrl} controls className="w-full h-16 rounded-full" />
          <button className="w-full py-6 bg-green-500 hover:bg-green-400 text-black text-3xl font-extrabold rounded-2xl uppercase tracking-wider transition active:scale-95 shadow-xl shadow-green-500/20 border-4 border-green-700">
            Send Alert 🚀
          </button>
        </div>
      )}
      
      {!isRecording && !audioUrl && (
         <div className="text-xl text-neutral-400 font-semibold max-w-sm text-center bg-neutral-800/50 p-6 rounded-2xl border border-neutral-700/50">
            Tap the big red button, speak your emergency clearly, then tap again to stop.
         </div>
      )}
    </div>
  );
}

export default App;
