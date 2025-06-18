//go:build azure

package service

import (
	"fmt"
	"github.com/Microsoft/cognitive-services-speech-sdk-go/audio"
	"github.com/Microsoft/cognitive-services-speech-sdk-go/speech"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"os"
)

func sessionStartedHandler(event speech.SessionEventArgs) {
	defer event.Close()
	fmt.Println("Session Started (ID=", event.SessionID, ")")
}

func sessionStoppedHandler(event speech.SessionEventArgs) {
	defer event.Close()
	fmt.Println("Session Stopped (ID=", event.SessionID, ")")
}

func recognizingHandler(event speech.SpeechRecognitionEventArgs) {
	defer event.Close()
	fmt.Println("Recognizing:", event.Result.Text)
}

func recognizedHandler(event speech.SpeechRecognitionEventArgs) {
	defer event.Close()
	fmt.Println("Recognized:", event.Result.Text)
}

func cancelledHandler(event speech.SpeechRecognitionCanceledEventArgs) {
	defer event.Close()
	fmt.Println("Received a cancellation: ", event.ErrorDetails)
	fmt.Println("Did you set the speech resource key and region values?")
}

func (v *VoiceService) CallVoiceStream(in ai_bots.VoiceBot_ConverseServer) error {
	speechKey := os.Getenv("AZURE_SPEECH_KEY")
	speechRegion := os.Getenv("AZURE_SPEECH_REGION")
	speechConfig, err := speech.NewSpeechConfigFromSubscription(speechKey, speechRegion)
	if err != nil {
		fmt.Println("Got an error: ", err)
		return err
	}
	defer speechConfig.Close()
	stream, err := audio.CreatePushAudioInputStream()
	if err != nil {
		panic(err.Error())
	}
	defer stream.Close()

	audioConfig, _ := audio.NewAudioConfigFromStreamInput(stream)
	defer audioConfig.Close()

	speechRecognizer, err := speech.NewSpeechRecognizerFromConfig(speechConfig, audioConfig)
	if err != nil {
		fmt.Println("Got an error: ", err)
		return err
	}
	defer speechRecognizer.Close()

	speechRecognizer.SessionStarted(sessionStartedHandler)
	speechRecognizer.SessionStopped(sessionStoppedHandler)
	speechRecognizer.Recognizing(recognizingHandler)
	speechRecognizer.Recognized(recognizedHandler)
	speechRecognizer.Canceled(func(event speech.SpeechRecognitionCanceledEventArgs) {
		defer event.Close()
		fmt.Println(event)
	})

	speechRecognizer.StartContinuousRecognitionAsync()
	defer speechRecognizer.StopContinuousRecognitionAsync()

	defer func() {
		fmt.Println("END")
	}()

	msg, err := in.Recv()

	for {

		msg, err = in.Recv()
		if err != nil {
			fmt.Println("Got an error: ", err)
			return err
		}

		err = stream.Write(msg.GetAudiodata().GetAudioBytes())
		if err != nil {
			fmt.Println("Got an error: ", err)
			return err
		}
	}

	return nil

}
